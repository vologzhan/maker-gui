package repository

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

// Endpoint, DTO-типы и поля через put/settle (FAQ 6, 7, 15): поля незаписанного endpoint или
// DTO-типа пишутся каскадом после родителя; ссылки полей на DTO-черновик по id переводятся в имя.

func (r *Repository) isController(id uuid.UUID) bool {
	_, ok := r.controllers[id]
	return ok
}

func (r *Repository) controllerExists(id uuid.UUID) bool {
	return r.isController(id) || r.controllerDrafts.has(id)
}

func (r *Repository) endpointKind() draftKind[models.EndpointValues] {
	return draftKind[models.EndpointValues]{
		store:    &r.endpointDrafts,
		errorsOf: r.EndpointErrors,
		ready:    func(d *Draft[models.EndpointValues]) bool { return r.isController(d.ParentId) },
		write:    r.writeEndpoint,
	}
}

// PutEndpoint сохраняет endpoint id; при создании родитель — контроллер или черновик контроллера.
// Путь незаписанного endpoint, выведенный из имени, следует за именем (как у записанного).
func (r *Repository) PutEndpoint(controllerId, id uuid.UUID, v models.EndpointValues, how Put) (models.FieldErrors, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		e, ok := r.endpoints[id]
		if !ok {
			return uuid.Nil, false
		}
		return e.Controller().Id(), true
	}
	controllerId, err := nodeParent(how, id, controllerId, written, &r.endpointDrafts, r.controllerExists, "endpoint")
	if err != nil {
		return nil, err
	}
	if _, ok := written(id); !ok {
		if d := r.endpointDrafts.find(id); d != nil {
			v.Path = models.FollowEndpointPath(d.Values.Name, d.Values.Path, v.Name, v.Path)
		}
	}

	return put(r, r.endpointKind(), controllerId, id, v, how)
}

// writeEndpoint создаёт endpoint с id черновика или изменяет записанный; path-поля
// регистрируются заново.
func (r *Repository) writeEndpoint(d *Draft[models.EndpointValues]) error {
	v := d.Values
	e, ok := r.endpoints[d.Id]
	if ok {
		if err := e.Update(v.Name, v.Method, v.Path); err != nil {
			return err
		}
	} else {
		c, err := r.Controller(d.ParentId)
		if err != nil {
			return err
		}
		if e, err = models.NewEndpoint(c, d.Id, v.Name, v.Method, v.Path); err != nil {
			return err
		}
		r.CreateEndpoint(e)
	}
	if err := r.resyncFields(e); err != nil {
		return err
	}

	return e.Controller().Service().Flush()
}

func (r *Repository) dtoKind() draftKind[models.DtoValues] {
	return draftKind[models.DtoValues]{
		store:    &r.dtoDrafts,
		errorsOf: r.DtoErrors,
		ready:    func(d *Draft[models.DtoValues]) bool { return r.isController(d.ParentId) },
		write:    r.writeDto,
	}
}

// PutDto сохраняет DTO-тип id; при создании родитель — контроллер или черновик контроллера.
// У контроллера, в шаблоне которого нет DTO-типов, — 400 без черновика.
func (r *Repository) PutDto(controllerId, id uuid.UUID, v models.DtoValues, how Put) (models.FieldErrors, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		d, ok := r.dtos[id]
		if !ok {
			return uuid.Nil, false
		}
		return d.Controller().Id(), true
	}
	controllerId, err := nodeParent(how, id, controllerId, written, &r.dtoDrafts, r.controllerExists, "dto")
	if err != nil {
		return nil, err
	}
	if c, ok := r.controllers[controllerId]; ok && !c.HasDtos() {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "template of controller '"+c.Name()+"' has no DTO types")
	}

	return put(r, r.dtoKind(), controllerId, id, v, how)
}

// writeDto создаёт DTO-тип с id черновика или переименовывает записанный; ссылки черновиков
// полей на новый тип по id переводятся в его имя.
func (r *Repository) writeDto(d *Draft[models.DtoValues]) error {
	if dto, ok := r.dtos[d.Id]; ok {
		old := dto.Name()
		if err := dto.Update(d.Values.Name); err != nil {
			return err
		}
		r.renameDtoDrafts(dto.Controller().Id(), old, dto.Name())

		return dto.Controller().Service().Flush()
	}
	c, err := r.Controller(d.ParentId)
	if err != nil {
		return err
	}
	dto, err := models.NewDto(c, d.Id, d.Values.Name)
	if err != nil {
		return err
	}
	r.CreateDto(dto)
	if err := c.Service().Flush(); err != nil {
		return err
	}
	ref := d.Id.String()
	for _, f := range r.fieldDrafts.items {
		if f.Values.Type.Name == ref {
			f.Values.Type.Name = strcase.ToSnake(dto.Name())
		}
	}

	return nil
}

// renameDtoDrafts — черновики полей контроллера controllerId с типом old получают новое имя типа
// name (№18): окна нет, ссылка следует за именем.
func (r *Repository) renameDtoDrafts(controllerId uuid.UUID, old, name string) {
	for _, d := range r.fieldDrafts.items {
		if d.Values.Type.Name == old && r.parentOf(d.ParentId) == controllerId {
			d.Values.Type.Name = name
		}
	}
}

func (r *Repository) fieldKind() draftKind[models.FieldValues] {
	return draftKind[models.FieldValues]{
		store:    &r.fieldDrafts,
		errorsOf: r.FieldErrorsOf,
		ready:    func(d *Draft[models.FieldValues]) bool { return r.isFieldParent(d.ParentId) },
		write:    r.writeField,
	}
}

// isFieldParent — записанный endpoint или DTO-тип.
func (r *Repository) isFieldParent(id uuid.UUID) bool {
	_, endpoint := r.endpoints[id]
	_, dto := r.dtos[id]
	return endpoint || dto
}

// PutField сохраняет поле id: родитель — endpoint (части request/response) или DTO-тип (часть dto),
// записанный или черновик. Часть задаётся при создании; неподходящая родителю часть — 400 (Р1).
func (r *Repository) PutField(parentId, id uuid.UUID, v models.FieldValues, how Put) (models.FieldErrors, error) {
	if f, ok := r.fields[id]; ok {
		v.Part = f.Part()
	} else if d := r.fieldDrafts.find(id); d != nil {
		v.Part = d.Values.Part
	}
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		f, ok := r.fields[id]
		if !ok {
			return uuid.Nil, false
		}
		return f.ParentId(), true
	}
	exists := func(id uuid.UUID) bool { return r.isFieldParent(id) || r.endpointDrafts.has(id) || r.dtoDrafts.has(id) }
	parentId, err := nodeParent(how, id, parentId, written, &r.fieldDrafts, exists, "field")
	if err != nil {
		return nil, err
	}
	if err := r.checkFieldPart(parentId, v.Part); err != nil {
		return nil, err
	}

	return put(r, r.fieldKind(), parentId, id, v, how)
}

// checkFieldPart — часть подходит родителю: dto — у DTO-типа, request/response — у endpoint;
// у endpoint сервиса без полей в шаблоне — 400.
func (r *Repository) checkFieldPart(parentId uuid.UUID, part models.Part) error {
	_, dto := r.dtos[parentId]
	if dto || r.dtoDrafts.has(parentId) {
		if part != models.PartDto {
			return models.FieldErr("part", "'%s' must be dto", part)
		}
		return nil
	}
	if part != models.PartRequest && part != models.PartResponse {
		return models.FieldErr("part", "'%s' must be request or response", part)
	}
	if s, ok := r.services[r.parentOf(r.parentOf(parentId))]; ok && !s.HasFields() {
		return echo.NewHTTPError(http.StatusBadRequest, "template of service '"+s.Name()+"' has no DTO fields")
	}

	return nil
}

// writeField создаёт поле с id черновика у записанного родителя или изменяет записанное.
func (r *Repository) writeField(d *Draft[models.FieldValues]) error {
	v := d.Values
	if f, ok := r.fields[d.Id]; ok {
		if err := f.Update(v.Name, v.Type, v.Source); err != nil {
			return err
		}
		return f.Controller().Service().Flush()
	}
	create, err := r.fieldCreator(d.ParentId, v.Part)
	if err != nil {
		return err
	}
	f, err := create(d.Id, v)
	if err != nil {
		return err
	}
	r.CreateField(f)

	return f.Controller().Service().Flush()
}
