package repository

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/models"
)

// Контроллеры, endpoint, файлы Dto, Dto и поля через put/settle (FAQ 6, 7, 15). Ссылки на Dto —
// id, поэтому после записи Dto черновики не переписываются.

// checkApi — у сервиса id (записанного или черновика) есть раздел API; проверяется до сохранения
// черновика (№47).
func (r *Repositories) checkApi(serviceId uuid.UUID) error {
	if s, ok := r.services[serviceId]; ok {
		return s.CheckApi()
	}
	d := r.serviceDrafts.find(serviceId)
	if d == nil {
		return nil
	}
	root, err := r.Root(d.Values.Template)
	if err != nil {
		return err
	}
	if !root.ServiceCaps().Api {
		return echo.NewHTTPError(http.StatusBadRequest, "template set '"+root.Name()+"' has no API section")
	}

	return nil
}

// apiReady — в сервис id можно писать контроллеры и файлы: он записан, и API на диске не пропал.
func (r *Repositories) apiReady(serviceId uuid.UUID) bool {
	s, ok := r.services[serviceId]
	return ok && s.HasApi()
}

func (r *Repositories) isController(id uuid.UUID) bool {
	_, ok := r.controllers[id]
	return ok
}

func (r *Repositories) controllerExists(id uuid.UUID) bool {
	return r.isController(id) || r.controllerDrafts.has(id)
}

func (r *Repositories) controllerKind() draftKind[models.ControllerValues] {
	return draftKind[models.ControllerValues]{
		store:    &r.controllerDrafts,
		errorsOf: r.ControllerErrors,
		ready:    func(d *Draft[models.ControllerValues]) bool { return r.apiReady(d.ParentId) },
		write:    r.writeController,
		created:  r.addOwnedFiles,
	}
}

// addOwnedFiles — черновики файлов обоих разделов, которые создаст новый контроллер id (№28).
func (r *Repositories) addOwnedFiles(id, serviceId uuid.UUID) {
	if r.isController(id) {
		return
	}
	for _, section := range models.Sections {
		r.fileDrafts.save(uuid.New(), serviceId, models.DtoFileValues{Section: section, Owner: id})
	}
}

// leaveOwner готовит файлы черновика контроллера id к его удалению: пустые удаляются, файлы с Dto
// остаются без владельца под нынешним именем.
func (r *Repositories) leaveOwner(id uuid.UUID) {
	for _, d := range r.ownedFiles(id) {
		if len(r.dtoDrafts.children(d.Id)) == 0 {
			r.fileDrafts.remove(d.Id)
			continue
		}
		d.Values.Name, d.Values.Owner = r.fileDraftName(d.Values), uuid.Nil
	}
}

func (r *Repositories) ownedFiles(controllerId uuid.UUID) []*Draft[models.DtoFileValues] {
	var out []*Draft[models.DtoFileValues]
	for _, d := range r.fileDrafts.items {
		if d.Values.Owner == controllerId {
			out = append(out, d)
		}
	}
	return out
}

// fileDraftName — имя файла v: своё или выведенное из черновика контроллера-владельца.
func (r *Repositories) fileDraftName(v models.DtoFileValues) string {
	if c := r.controllerDrafts.find(v.Owner); c != nil {
		return models.SnakeName(c.Values.Name)
	}
	return v.Name
}

// PutController сохраняет контроллер id; при создании родитель — сервис или черновик сервиса serviceId.
func (r *Repositories) PutController(serviceId, id uuid.UUID, v models.ControllerValues, how Put) (models.FieldErrors, error) {
	serviceId, err := r.controllerParent(serviceId, id, how)
	if err != nil {
		return nil, err
	}
	if err := r.checkApi(serviceId); err != nil {
		return nil, err
	}

	return put(r, r.controllerKind(), serviceId, id, v, how)
}

// controllerParent — сервис записанного контроллера или черновика id; при создании — serviceId.
func (r *Repositories) controllerParent(serviceId, id uuid.UUID, how Put) (uuid.UUID, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		c, ok := r.controllers[id]
		if !ok {
			return uuid.Nil, false
		}
		return c.Service().Id(), true
	}
	return nodeParent(how, id, serviceId, written, &r.controllerDrafts, r.serviceExists, "controller")
}

// writeController создаёт контроллер с id черновика вместе с его файлами или изменяет записанный.
func (r *Repositories) writeController(d *Draft[models.ControllerValues]) error {
	if c, ok := r.controllers[d.Id]; ok {
		return r.writeEdit(r.controllerEdit(d.Id, d.Values), func() error { return c.Update(d.Values.Name, d.Values.Path) })
	}
	s, err := r.Service(d.ParentId)
	if err != nil {
		return err
	}
	var written []writtenGroup
	err = r.changeApi(s, nil, func() error {
		if written, err = r.writeGroups(s, d); err != nil {
			return err
		}
		c, err := models.NewController(s, d.Id, d.Values.Name, d.Values.Path)
		if err == nil {
			r.CreateController(c)
		}
		return err
	})
	if err != nil {
		return err
	}
	for _, g := range written {
		for _, dto := range r.dtoDrafts.children(g.draft) {
			dto.ParentId = g.file
		}
		r.fileDrafts.remove(g.draft)
	}

	return nil
}

// writtenGroup — черновик файла, вместо которого на диске файл file (тот же id или уже бывший файл).
type writtenGroup struct{ draft, file uuid.UUID }

// writeGroups создаёт файлы с именем нового контроллера c; существующие остаются (№38). Ответ —
// черновики, которые этими файлами стали: файлы контроллера и ручные с тем же именем.
func (r *Repositories) writeGroups(s *models.Service, c *Draft[models.ControllerValues]) ([]writtenGroup, error) {
	name := models.SnakeName(c.Values.Name)
	var out []writtenGroup
	for _, section := range models.Sections {
		id := uuid.New()
		var drafts []uuid.UUID
		for _, d := range r.fileDrafts.children(s.Id()) {
			_, isWritten := r.files[d.Id]
			if isWritten || d.Values.Section != section || d.Values.Owner != c.Id && d.Values.Name != name {
				continue
			}
			drafts = append(drafts, d.Id)
			id = drafts[0]
		}
		file, err := s.FindDtoFile(section, name)
		if err != nil {
			return nil, err
		}
		if file == nil {
			if file, err = models.NewDtoFile(s, section, id, name); err != nil {
				return nil, err
			}
		}
		r.CreateDtoFile(file)
		for _, draft := range drafts {
			out = append(out, writtenGroup{draft, file.Id()})
		}
	}

	return out, nil
}

func (r *Repositories) endpointKind() draftKind[models.EndpointValues] {
	return draftKind[models.EndpointValues]{
		store:    &r.endpointDrafts,
		errorsOf: r.EndpointErrors,
		ready: func(d *Draft[models.EndpointValues]) bool {
			return r.isController(d.ParentId) || r.clients[d.ParentId] != nil
		},
		write: r.writeEndpoint,
	}
}

// PutEndpoint сохраняет endpoint id; при создании родитель ownerId — контроллер, ручной клиент или их
// черновик. Путь незаписанного endpoint контроллера, выведенный из имени, следует за именем (как у
// записанного); таймаут и повторы бывают только у метода клиента.
func (r *Repositories) PutEndpoint(ownerId, id uuid.UUID, v models.EndpointValues, how Put) (models.FieldErrors, error) {
	if err := r.CheckNotClientPart(ownerId, id); err != nil {
		return nil, err
	}
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		e, ok := r.endpoints[id]
		if !ok {
			return uuid.Nil, false
		}
		return e.Parent(), true
	}
	ownerId, err := nodeParent(how, id, ownerId, written, &r.endpointDrafts, r.endpointOwnerExists, "endpoint")
	if err != nil {
		return nil, err
	}
	if r.isManual(ownerId) {
		return put(r, r.endpointKind(), ownerId, id, v, how)
	}
	v.TimeoutMs, v.Retries = nil, nil
	if _, ok := written(id); !ok {
		if d := r.endpointDrafts.find(id); d != nil {
			v.Path = models.FollowEndpointPath(d.Values.Name, d.Values.Path, v.Name, v.Path)
		}
	}

	return put(r, r.endpointKind(), ownerId, id, v, how)
}

// writeEndpoint создаёт endpoint с id черновика или изменяет записанный.
func (r *Repositories) writeEndpoint(d *Draft[models.EndpointValues]) error {
	if e, ok := r.endpoints[d.Id]; ok && r.isSourced(e.Parent()) {
		if err := e.SetCall(d.Values.TimeoutMs, d.Values.Retries); err != nil {
			return err
		}
		return e.Service().Flush()
	}
	if e, ok := r.endpoints[d.Id]; ok {
		edit, err := r.endpointEdit(d.ParentId, d.Id, d.Values)
		if err != nil {
			return err
		}
		return r.writeEdit(edit, func() error { return e.Update(d.Values) })
	}

	return r.changeApi(r.area(r.areaOf(d.ParentId)).Service(), nil, func() error {
		e, err := r.newEndpoint(d)
		if err == nil {
			r.CreateEndpoint(e)
		}
		return err
	})
}

func (r *Repositories) newEndpoint(d *Draft[models.EndpointValues]) (*models.Endpoint, error) {
	if c, ok := r.clients[d.ParentId]; ok {
		return models.NewClientEndpoint(c, d.Id, d.Values)
	}
	c, err := r.Controller(d.ParentId)
	if err != nil {
		return nil, err
	}

	return models.NewEndpoint(c, d.Id, d.Values)
}

func (r *Repositories) fileKind() draftKind[models.DtoFileValues] {
	return draftKind[models.DtoFileValues]{
		store:    &r.fileDrafts,
		errorsOf: r.DtoFileErrors,
		// файл черновика контроллера пишется вместе с контроллером
		ready: func(d *Draft[models.DtoFileValues]) bool { return d.Values.Owner == uuid.Nil && r.apiReady(d.ParentId) },
		write: r.writeDtoFile,
	}
}

// PutDtoFile сохраняет файл Dto id; при создании родитель — сервис или черновик сервиса serviceId,
// раздел — v.Section, дальше он не меняется. Ручное имя файла черновика контроллера снимает владельца.
func (r *Repositories) PutDtoFile(serviceId, id uuid.UUID, v models.DtoFileValues, how Put) (models.FieldErrors, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		f, ok := r.files[id]
		if !ok {
			return uuid.Nil, false
		}
		return f.Area().Id(), true
	}
	serviceId, err := nodeParent(how, id, serviceId, written, &r.fileDrafts, r.serviceExists, "file")
	if err != nil {
		return nil, err
	}
	if err := r.checkDtoFiles(serviceId); err != nil {
		return nil, err
	}
	v.Name, v.Owner = models.SnakeName(v.Name), uuid.Nil
	if f, ok := r.files[id]; ok {
		v.Section = f.Section()
	} else if d := r.fileDrafts.find(id); d != nil {
		v.Section = d.Values.Section
		if v.Name == r.fileDraftName(d.Values) {
			v.Name, v.Owner = d.Values.Name, d.Values.Owner
		}
	}
	if v.Section != models.SectionRequest && v.Section != models.SectionResponse {
		return nil, models.FieldErr("section", "'%s' must be request or response", v.Section)
	}

	return put(r, r.fileKind(), serviceId, id, v, how)
}

// writeDtoFile создаёт файл с id черновика или переименовывает записанный.
func (r *Repositories) writeDtoFile(d *Draft[models.DtoFileValues]) error {
	if f, ok := r.files[d.Id]; ok {
		return r.writeEdit(r.fileEdit(d.Id, d.Values), func() error { return f.Rename(d.Values.Name) })
	}
	s, err := r.Service(d.ParentId)
	if err != nil {
		return err
	}

	return r.changeApi(s, nil, func() error {
		f, err := models.NewDtoFile(s, d.Values.Section, d.Id, d.Values.Name)
		if err == nil {
			r.CreateDtoFile(f)
		}
		return err
	})
}

func (r *Repositories) dtoKind() draftKind[models.DtoValues] {
	return draftKind[models.DtoValues]{
		store:    &r.dtoDrafts,
		errorsOf: r.DtoErrors,
		ready:    func(d *Draft[models.DtoValues]) bool { _, ok := r.files[d.ParentId]; return ok },
		write:    r.writeDto,
	}
}

// PutDto сохраняет Dto id в файле fileId, записанном или черновике. Другой файл того же раздела у
// существующего Dto — перенос (№30); uuid.Nil — файл прежний.
func (r *Repositories) PutDto(fileId, id uuid.UUID, v models.DtoValues, how Put) (models.FieldErrors, error) {
	fileId, err := r.dtoTarget(fileId, id, how)
	if err != nil {
		return nil, err
	}
	v.Name = models.SnakeName(v.Name)

	return put(r, r.dtoKind(), fileId, id, v, how)
}

// dtoTarget — файл, в котором Dto id должен оказаться по запросу с файлом fileId.
func (r *Repositories) dtoTarget(fileId, id uuid.UUID, how Put) (uuid.UUID, error) {
	if err := r.CheckNotClientPart(fileId, id); err != nil {
		return uuid.Nil, err
	}
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		_, ok := r.dtos[id]
		return r.dtoFile(id), ok
	}
	fileExists := func(id uuid.UUID) bool { _, _, ok := r.filePlace(id); return ok }
	current, err := nodeParent(how, id, fileId, written, &r.dtoDrafts, fileExists, "dto")
	if err != nil || fileId == uuid.Nil {
		return current, err
	}
	area, section, _ := r.filePlace(current)
	if a, sec, ok := r.filePlace(fileId); !ok || a != area || sec != section {
		return uuid.Nil, models.FieldErr("file_id", "file is not found in %s", section)
	}

	return fileId, nil
}

// writeDto создаёт Dto с id черновика или переносит и переименовывает записанный. Перенос — первым:
// его ошибки возвращаются до любых изменений, а имя уже проверено.
func (r *Repositories) writeDto(d *Draft[models.DtoValues]) error {
	file, err := r.DtoFile(d.ParentId)
	if err != nil {
		return err
	}
	dto, ok := r.dtos[d.Id]
	if !ok {
		return r.changeApi(file.Service(), nil, func() error {
			dto, err := models.NewDto(file, d.Id, d.Values.Name)
			if err == nil {
				r.CreateDto(dto)
			}
			return err
		})
	}

	return r.writeEdit(r.dtoEdit(d.ParentId, d.Id, d.Values), func() error {
		if err := dto.Move(file); err != nil {
			return err
		}
		// и с прежним именем: запись файла приводит UserDTO к UserDto, ссылки должны последовать
		return dto.Rename(d.Values.Name)
	})
}

func (r *Repositories) fieldKind() draftKind[models.FieldValues] {
	return draftKind[models.FieldValues]{
		store:    &r.fieldDrafts,
		errorsOf: r.FieldErrorsOf,
		ready:    func(d *Draft[models.FieldValues]) bool { _, ok := r.dtos[d.ParentId]; return ok },
		write:    r.writeField,
	}
}

// PutField сохраняет поле id; при создании родитель — Dto или черновик Dto. Раздел — раздел Dto.
func (r *Repositories) PutField(dtoId, id uuid.UUID, v models.FieldValues, how Put) (models.FieldErrors, error) {
	dtoId, section, err := r.fieldPlace(dtoId, id, how)
	if err != nil {
		return nil, err
	}
	v.Section = section

	return put(r, r.fieldKind(), dtoId, id, v, how)
}

// fieldPlace — Dto поля id, записанного или черновика, и раздел; при создании Dto — dtoId.
func (r *Repositories) fieldPlace(dtoId, id uuid.UUID, how Put) (uuid.UUID, models.Section, error) {
	if err := r.CheckNotClientPart(dtoId, id); err != nil {
		return uuid.Nil, "", err
	}
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		f, ok := r.fields[id]
		if !ok {
			return uuid.Nil, false
		}
		return f.Dto().Id(), true
	}
	exists := func(id uuid.UUID) bool { return r.dtoFile(id) != uuid.Nil }
	dtoId, err := nodeParent(how, id, dtoId, written, &r.fieldDrafts, exists, "field")
	_, section, _ := r.filePlace(r.dtoFile(dtoId))

	return dtoId, section, err
}

// writeField создаёт поле с id черновика у записанного Dto или изменяет записанное.
func (r *Repositories) writeField(d *Draft[models.FieldValues]) error {
	dto, err := r.Dto(d.ParentId)
	if err != nil {
		return err
	}

	return r.writeEdit(r.fieldEdit(d.ParentId, d.Id, d.Values), func() error {
		if f, ok := r.fields[d.Id]; ok {
			return f.Update(d.Values)
		}
		f, err := models.NewField(dto, d.Id, d.Values)
		if err == nil {
			r.CreateField(f)
		}
		return err
	})
}

// filePlace — область API (сервис или ручной клиент) и раздел файла id, записанного или черновика.
func (r *Repositories) filePlace(id uuid.UUID) (uuid.UUID, models.Section, bool) {
	if f, ok := r.files[id]; ok {
		return f.Area().Id(), f.Section(), true
	}
	if d := r.fileDrafts.find(id); d != nil {
		return d.ParentId, d.Values.Section, true
	}

	return uuid.Nil, "", false
}

// dtoFile — файл Dto id с учётом незаписанного переноса; uuid.Nil — такого Dto нет.
func (r *Repositories) dtoFile(id uuid.UUID) uuid.UUID {
	if d := r.dtoDrafts.find(id); d != nil {
		return d.ParentId
	}
	if d, ok := r.dtos[id]; ok {
		return d.File().Id()
	}

	return uuid.Nil
}
