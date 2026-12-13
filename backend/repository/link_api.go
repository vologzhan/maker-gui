package repository

import (
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// apiGraph — снимок раздела API сервиса для списков окна: записанное в порядке чтения, затем черновики.
// Черновик endpoint renamed не входит: его значения меняет сама правка, и список от них не зависит.
func (r *Repositories) apiGraph(serviceId, renamed uuid.UUID) (models.ApiGraph, error) {
	var g models.ApiGraph
	if s, ok := r.services[serviceId]; ok {
		if err := r.writtenControllers(&g, s, renamed); err != nil {
			return g, err
		}
	}
	for _, d := range r.controllerDrafts.children(serviceId) {
		if !r.isController(d.Id) {
			g.Controllers = append(g.Controllers, models.ApiController{Id: d.Id, Name: d.Values.Name, Draft: true, Unsaved: true})
		}
	}
	for _, c := range g.Controllers {
		for _, d := range r.endpointDrafts.children(c.Id) {
			if _, written := r.endpoints[d.Id]; !written {
				g.Endpoints = append(g.Endpoints, models.ApiEndpoint{
					Id: d.Id, Controller: c.Id, Name: d.Values.Name, Dtos: dtoIds(d.Values.Request, d.Values.Response), Draft: true,
				})
			}
		}
	}
	for _, section := range models.Sections {
		if err := r.graphSection(&g, serviceId, section); err != nil {
			return g, err
		}
	}

	return g, nil
}

// writtenControllers — записанные контроллеры и endpoint.
func (r *Repositories) writtenControllers(g *models.ApiGraph, s *models.Service, renamed uuid.UUID) error {
	controllers, err := s.Controllers()
	if err != nil {
		return err
	}
	for _, c := range controllers {
		g.Controllers = append(g.Controllers, models.ApiController{Id: c.Id(), Name: c.Name(), Draft: r.controllerDrafts.has(c.Id())})
		endpoints, err := c.Endpoints()
		if err != nil {
			return err
		}
		for _, e := range endpoints {
			v, err := e.Values()
			if _, err := fieldErrors(err); err != nil {
				return err
			}
			taken, err := e.HttpNameTaken()
			if err != nil {
				return err
			}
			node := models.ApiEndpoint{
				Id: e.Id(), Controller: c.Id(), Name: v.Name, Dtos: dtoIds(v.Request, v.Response),
				HandlerChanged: e.HandlerChanged(), HttpNameTaken: taken,
			}
			if d := r.endpointDrafts.find(e.Id()); d != nil && e.Id() != renamed {
				node.Draft, node.Dtos = true, dtoIds(v.Request, v.Response, d.Values.Request, d.Values.Response)
			}
			g.Endpoints = append(g.Endpoints, node)
		}
	}

	return nil
}

// graphSection — файлы, Dto и поля раздела. Dto числится в файле, где его показывает дерево.
func (r *Repositories) graphSection(g *models.ApiGraph, serviceId uuid.UUID, section models.Section) error {
	methods := map[uuid.UUID][]string{}
	if s, ok := r.services[serviceId]; ok {
		files, err := s.DtoFiles(section)
		if err != nil {
			return err
		}
		for _, f := range files {
			g.Files = append(g.Files, models.ApiFile{Id: f.Id(), Section: section, Name: f.Name(), Draft: r.fileDrafts.has(f.Id())})
		}
		if methods, err = s.FactoryMethods(section); err != nil {
			return err
		}
	}
	for _, d := range r.fileDrafts.children(serviceId) {
		if _, written := r.files[d.Id]; !written && d.Values.Section == section {
			g.Files = append(g.Files, models.ApiFile{
				Id: d.Id, Section: section, Name: r.fileDraftName(d.Values), Owner: d.Values.Owner, Draft: true,
			})
		}
	}

	written, drafts, err := r.sectionDtos(serviceId, section)
	if err != nil {
		return err
	}
	for _, d := range written {
		g.Dtos = append(g.Dtos, models.ApiDto{
			Id: d.Id(), File: r.dtoFile(d.Id()), Name: d.Name(), Draft: r.dtoDrafts.has(d.Id()),
			FactoryChanged: d.FactoryChanged(), MethodFiles: methods[d.Id()],
		})
		fields, err := d.Fields()
		if err != nil {
			return err
		}
		for _, f := range fields {
			node := models.ApiField{Id: f.Id(), Dto: d.Id(), Name: f.Name(), Dtos: dtoIds(writtenRef(f))}
			if draft := r.fieldDrafts.find(f.Id()); draft != nil {
				node.Draft, node.Dtos = true, dtoIds(writtenRef(f), objectDto(draft.Values.Type))
			}
			g.Fields = append(g.Fields, node)
		}
		r.graphFieldDrafts(g, d.Id())
	}
	for _, d := range drafts {
		if _, isWritten := r.dtos[d.Id]; !isWritten {
			g.Dtos = append(g.Dtos, models.ApiDto{Id: d.Id, File: d.ParentId, Name: d.Values.Name, Draft: true})
			r.graphFieldDrafts(g, d.Id)
		}
	}

	return nil
}

func (r *Repositories) graphFieldDrafts(g *models.ApiGraph, dtoId uuid.UUID) {
	for _, d := range r.fieldDrafts.children(dtoId) {
		if _, written := r.fields[d.Id]; !written {
			g.Fields = append(g.Fields, models.ApiField{Id: d.Id, Dto: dtoId, Name: d.Values.Name, Dtos: dtoIds(objectDto(d.Values.Type)), Draft: true})
		}
	}
}

// writtenRef — Dto типа записанного поля; uuid.Nil — скаляр или неизвестный тип.
func writtenRef(f *models.Field) uuid.UUID {
	t, err := f.Type()
	if err != nil {
		return uuid.Nil
	}
	return objectDto(t)
}

// objectDto — Dto типа object; у скаляра в черновике может остаться id прежнего выбора.
func objectDto(t typeconv.FieldType) uuid.UUID {
	if t.Name != typeconv.Object {
		return uuid.Nil
	}
	return t.Dto
}

// dtoIds — непустые id без повторов.
func dtoIds(ids ...uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range ids {
		if id != uuid.Nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// UpdateController — PUT контроллера id: переименование со списком связанных файлов и Dto (№27, №29).
// Не nil-список — ничего не записано и черновик не менялся: нужен (новый) выбор. Так же устроены
// UpdateEndpoint, UpdateDtoFile и UpdateDto.
func (r *Repositories) UpdateController(id uuid.UUID, v models.ControllerValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	if !r.controllerExists(id) {
		return nil, nil, notFound("repository: controller '%s' not found", id)
	}

	return updateLinked(r, r.controllerKind(), apiRename{r.parentOf(id), id, v.Name, r.isController(id)}, r.parentOf(id), v, req,
		func() (models.FieldErrors, error) { return r.PutController(uuid.Nil, id, v, PutUpdate) })
}

// UpdateEndpoint — PUT endpoint id: список — Dto с автоименем, выбранные у него (№29, №48).
func (r *Repositories) UpdateEndpoint(id uuid.UUID, v models.EndpointValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	controllerId, written, err := r.endpointPlace(id)
	if err != nil {
		return nil, nil, err
	}

	return updateLinked(r, r.endpointKind(), apiRename{r.parentOf(controllerId), id, v.Name, written}, controllerId, v, req,
		func() (models.FieldErrors, error) { return r.PutEndpoint(uuid.Nil, id, v, PutUpdate) })
}

// endpointPlace — контроллер endpoint id и записан ли endpoint; нет такого — 404.
func (r *Repositories) endpointPlace(id uuid.UUID) (uuid.UUID, bool, error) {
	if e, ok := r.endpoints[id]; ok {
		return e.Controller().Id(), true, nil
	}
	if d := r.endpointDrafts.find(id); d != nil {
		return d.ParentId, false, nil
	}

	return uuid.Nil, false, notFound("repository: endpoint '%s' not found", id)
}

// UpdateDtoFile — PUT файла id: список — контроллер его имени и файл второго раздела (№27).
func (r *Repositories) UpdateDtoFile(id uuid.UUID, v models.DtoFileValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	serviceId, section, ok := r.filePlace(id)
	if !ok {
		return nil, nil, notFound("repository: file '%s' not found", id)
	}
	v.Section, v.Name = section, models.SnakeName(v.Name)
	_, written := r.files[id]

	return updateLinked(r, r.fileKind(), apiRename{serviceId, id, v.Name, written}, serviceId, v, req,
		func() (models.FieldErrors, error) { return r.PutDtoFile(uuid.Nil, id, v, PutUpdate) })
}

// UpdateDto — PUT Dto id, в том числе перенос в файл fileId: список — предупреждение о рукописном коде (№45).
func (r *Repositories) UpdateDto(fileId, id uuid.UUID, v models.DtoValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	fileId, err := r.dtoTarget(fileId, id, PutUpdate)
	if err != nil {
		return nil, nil, err
	}
	serviceId, _, _ := r.filePlace(fileId)
	v.Name = models.SnakeName(v.Name)
	_, written := r.dtos[id]

	return updateLinked(r, r.dtoKind(), apiRename{serviceId, id, v.Name, written}, fileId, v, req,
		func() (models.FieldErrors, error) { return r.PutDto(fileId, id, v, PutUpdate) })
}

// apiRename — новое имя узла API id сервиса service.
type apiRename struct {
	service, id uuid.UUID
	name        string
	written     bool
}

// updateLinked — put со списком переименования rename. Значения с ошибками сохраняются в черновик без
// списка: записанный узел не пишется, а у черновика список ждёт только годного имени.
func updateLinked[V models.DraftValues](r *Repositories, k draftKind[V], rename apiRename, parentId uuid.UUID, v V, req LinkRequest, put func() (models.FieldErrors, error)) (models.FieldErrors, *models.LinkList, error) {
	errs, err := k.errorsOf(parentId, rename.id, v)
	if err != nil {
		return nil, nil, err
	}
	if rename.written && len(errs) > 0 || hasError(errs, "name") {
		errs, err := put()
		return errs, nil, err
	}
	list, err := r.apiRenameLinks(rename)
	if err != nil {
		return nil, nil, err
	}
	if list.Version() == "" {
		errs, err := put()
		return errs, nil, err
	}
	ops, ok := models.Resolve(list, req.Choices)
	if req.Preview || req.Version != list.Version() || !ok {
		return nil, &list, nil
	}
	if rename.written {
		c := confirmedLinks{rename.id, list.Version(), req.Choices}
		return nil, nil, confirmedPut(r, k.store, c, put)
	}
	if err := r.renameLinkedOfDraft(rename.service, ops); err != nil {
		return nil, nil, err
	}
	errs, err = put()

	return errs, nil, err
}

// apiRenameLinks — список переименования узла API.
func (r *Repositories) apiRenameLinks(rename apiRename) (models.LinkList, error) {
	g, err := r.apiGraph(rename.service, rename.id)
	if err != nil {
		return models.LinkList{}, err
	}
	links := models.RenameDtoLinks
	if r.controllerExists(rename.id) {
		links = models.RenameControllerLinks
	} else if _, _, err := r.endpointPlace(rename.id); err == nil {
		links = models.RenameEndpointLinks
	} else if _, _, ok := r.filePlace(rename.id); ok {
		links = models.RenameFileLinks
	}

	return links(g, rename.id, rename.name), nil
}

// writeRenamed записывает узел API id сервиса s функцией update вместе со связанными по выбору из put:
// один Flush. У правки есть список, а выбора нет — ошибка поля name, ничего не изменено (Р1).
func (r *Repositories) writeRenamed(id uuid.UUID, s *models.Service, name string, update func() error) error {
	list, err := r.apiRenameLinks(apiRename{s.Id(), id, name, true})
	if err != nil {
		return err
	}
	ops, ok := r.confirmedOps(id, list)
	if !ok {
		return models.FieldErrors{{Name: "name", Message: confirmLinked}}
	}
	if err := update(); err != nil {
		return err
	}
	after, err := r.renameLinked(ops)
	if err != nil {
		return err
	}
	if err := s.Flush(); err != nil {
		return err
	}
	after()

	return nil
}

// renameLinkedOfDraft — связанные переименования незаписанного узла: записанные — одной записью, затем черновики.
func (r *Repositories) renameLinkedOfDraft(serviceId uuid.UUID, ops []models.LinkOp) error {
	s, ok := r.services[serviceId]
	if !ok {
		after, err := r.renameLinked(ops)
		if err == nil {
			after()
		}
		return err
	}

	return r.writeDraft(func() error {
		after, err := r.renameLinked(ops)
		if err != nil {
			return err
		}
		if err := s.Flush(); err != nil {
			return err
		}
		after()
		return nil
	})
}

// renameLinked переименовывает записанные узлы из ops; after меняет их черновики, звать после Flush.
// Имя в черновике меняется, если человек его не правил.
func (r *Repositories) renameLinked(ops []models.LinkOp) (after func(), err error) {
	var drafts []func()
	for _, op := range ops {
		switch op.Kind {
		case models.OpRenameController:
			old := ""
			if c, ok := r.controllers[op.Id]; ok {
				old = c.Name()
				err = c.Update(op.Name, c.Path())
			}
			drafts = append(drafts, func() {
				if d := r.controllerDrafts.find(op.Id); d != nil && d.Values.Name == old {
					d.Values.Name, d.WriteErrors = op.Name, nil
				}
			})
		case models.OpRenameFile:
			old := ""
			if f, ok := r.files[op.Id]; ok {
				old = f.Name()
				err = f.Rename(op.Name)
			} else if d := r.fileDrafts.find(op.Id); d != nil {
				old = d.Values.Name
			}
			drafts = append(drafts, func() {
				if d := r.fileDrafts.find(op.Id); d != nil && d.Values.Name == old {
					d.Values.Name, d.WriteErrors = op.Name, nil
				}
			})
		case models.OpRenameDto:
			old := ""
			if dto, ok := r.dtos[op.Id]; ok {
				old = dto.Name()
				err = dto.Rename(op.Name)
			} else if d := r.dtoDrafts.find(op.Id); d != nil {
				old = d.Values.Name
			}
			drafts = append(drafts, func() {
				if d := r.dtoDrafts.find(op.Id); d != nil && d.Values.Name == old {
					d.Values.Name, d.WriteErrors = op.Name, nil
				}
			})
		}
		if err != nil {
			return nil, midWrite(err)
		}
	}

	return func() {
		for _, change := range drafts {
			change()
		}
	}, nil
}

// midWrite — ошибка посреди правки нескольких узлов. Ошибки полей означают «ничего не изменено», здесь
// это не так: исходники надо перечитать (writeDraft).
func midWrite(err error) error {
	var fieldErrs models.FieldErrors
	if errors.As(err, &fieldErrs) {
		return errors.New(fieldErrs.Error())
	}
	return err
}

// EndpointDto — новый Dto для endpoint (№23): раздел, имя и файл. FileName не пусто — файла ещё нет,
// он создаётся с id File.
type EndpointDto struct {
	Endpoint uuid.UUID
	Section  models.Section
	Dto      uuid.UUID
	Name     string
	File     uuid.UUID
	FileName string
}

// CreateEndpointDto создаёт Dto (и файл) и выбирает его у endpoint: всё, что можно записать, — одной
// записью, остальное — черновиками. Повтор с теми же id второй Dto не создаёт; при ошибке не остаётся
// ничего. Ошибки имени файла — у file_name.
func (r *Repositories) CreateEndpointDto(v EndpointDto) error {
	controllerId, written, err := r.endpointPlace(v.Endpoint)
	if err != nil {
		return err
	}
	serviceId := r.parentOf(controllerId)
	v.Name, v.FileName = models.SnakeName(v.Name), models.SnakeName(v.FileName)
	newFile, newDto, err := r.checkEndpointDto(serviceId, v)
	if err != nil {
		return err
	}

	// черновик endpoint или неизвестный тип второго раздела пишет settle по обычным правилам
	direct := written && !r.endpointDrafts.has(v.Endpoint)
	if direct {
		unknown, err := r.unknownTypes(v.Endpoint)
		if err != nil {
			return err
		}
		direct = len(unknown) == 0
	}
	_, fileWritten := r.files[v.File]
	_, dtoWritten := r.dtos[v.Dto]
	if r.apiReady(serviceId) && (newFile || fileWritten) && (newDto || dtoWritten) {
		err := r.writeDraft(func() error { return r.writeEndpointDto(r.services[serviceId], v, newFile, newDto, direct) })
		if err != nil || direct {
			return err
		}
	} else {
		if newFile {
			r.fileDrafts.save(v.File, serviceId, models.DtoFileValues{Section: v.Section, Name: v.FileName})
		}
		if newDto {
			r.dtoDrafts.save(v.Dto, v.File, models.DtoValues{Name: v.Name})
		}
	}
	if err := r.selectDto(controllerId, v); err != nil {
		return err
	}
	_, err = r.settle()

	return err
}

// checkEndpointDto — ошибки запроса; newFile, newDto — чего из него ещё нет.
func (r *Repositories) checkEndpointDto(serviceId uuid.UUID, v EndpointDto) (newFile, newDto bool, err error) {
	if v.Section != models.SectionRequest && v.Section != models.SectionResponse {
		return false, false, models.FieldErr("section", "'%s' must be request or response", v.Section)
	}
	if file := r.dtoFile(v.Dto); file != uuid.Nil {
		if s, section, _ := r.filePlace(file); s != serviceId || section != v.Section {
			return false, false, models.FieldErr("dto_id", "Dto is not found in %s", v.Section)
		}
		return false, false, nil
	}

	var errs models.FieldErrors
	fileService, section, exists := r.filePlace(v.File)
	if newFile = !exists && v.FileName != ""; newFile {
		fileErrs, err := r.DtoFileErrors(serviceId, v.File, models.DtoFileValues{Section: v.Section, Name: v.FileName})
		if err != nil {
			return false, false, err
		}
		for _, e := range fileErrs {
			errs = append(errs, models.FieldError{Name: "file_name", Message: e.Message})
		}
	} else if !exists || fileService != serviceId || section != v.Section {
		errs = append(errs, models.FieldError{Name: "file_id", Message: "file is not found in " + string(v.Section)})
	}
	nameErrs, err := r.dtoNameErrors(serviceId, v.Section, v.Dto, models.DtoValues{Name: v.Name})
	if err != nil {
		return false, false, err
	}
	if errs = append(nameErrs, errs...); len(errs) > 0 {
		return false, false, errs
	}

	return newFile, true, nil
}

// writeEndpointDto — файл, Dto и выбор у записанного endpoint (direct) одним Flush.
func (r *Repositories) writeEndpointDto(s *models.Service, v EndpointDto, newFile, newDto, direct bool) error {
	if newFile {
		f, err := models.NewDtoFile(s, v.Section, v.File, v.FileName)
		if err != nil {
			return err
		}
		r.CreateDtoFile(f)
	}
	if newDto {
		dto, err := models.NewDto(r.files[v.File], v.Dto, v.Name)
		if err != nil {
			return midWrite(err)
		}
		r.CreateDto(dto)
	}
	if direct {
		e := r.endpoints[v.Endpoint]
		values, err := e.Values()
		if err != nil {
			return midWrite(err)
		}
		if err := e.Update(v.choose(values)); err != nil {
			return midWrite(err)
		}
	}

	return s.Flush()
}

// choose — значения endpoint с выбранным Dto.
func (v EndpointDto) choose(values models.EndpointValues) models.EndpointValues {
	if v.Section == models.SectionRequest {
		values.Request = v.Dto
	} else {
		values.Response = v.Dto
	}
	return values
}

// selectDto выбирает Dto в черновике endpoint; нет черновика — он появляется поверх записанного.
func (r *Repositories) selectDto(controllerId uuid.UUID, v EndpointDto) error {
	d := r.endpointDrafts.find(v.Endpoint)
	if d != nil {
		d.Values, d.WriteErrors = v.choose(d.Values), nil
		return nil
	}
	values, err := r.endpoints[v.Endpoint].Values()
	if _, err := fieldErrors(err); err != nil {
		return err
	}
	r.endpointDrafts.save(v.Endpoint, controllerId, v.choose(values))

	return nil
}

// EndpointDtoName — имя нового Dto раздела для endpoint по умолчанию: <контроллер>_<endpoint>, занятое — с
// номером (№25). Имена — с учётом черновиков.
func (r *Repositories) EndpointDtoName(id uuid.UUID, section models.Section) (string, error) {
	controllerId, _, err := r.endpointPlace(id)
	if err != nil {
		return "", err
	}
	if !slices.Contains(models.Sections, section) {
		return "", models.FieldErr("section", "'%s' must be request or response", section)
	}
	controller, endpoint := "", ""
	if d := r.controllerDrafts.find(controllerId); d != nil {
		controller = d.Values.Name
	} else if c, ok := r.controllers[controllerId]; ok {
		controller = c.Name()
	}
	if d := r.endpointDrafts.find(id); d != nil {
		endpoint = d.Values.Name
	} else if e, ok := r.endpoints[id]; ok {
		endpoint = e.Name()
	}
	written, drafts, err := r.sectionDtos(r.parentOf(controllerId), section)
	if err != nil {
		return "", err
	}
	var taken []string
	for _, d := range written {
		taken = append(taken, d.Name())
	}
	for _, d := range drafts {
		if d.Values.Name != "" {
			taken = append(taken, d.Values.Name)
		}
	}

	return models.DtoAutoName(controller, endpoint, taken), nil
}
