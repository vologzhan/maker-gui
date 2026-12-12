package repository

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// Проверка узла в контексте (FAQ 3, 15): собственные ошибки значений, имя, занятое соседями
// (имена на диске и имена черновиков — запись не должна упереться в старое имя соседа),
// и ссылки на другие узлы. Репозиторий собирает списки, решают models.TakenName и models.RefErrors.

func draftNames[V models.DraftValues](list []*Draft[V], name func(V) string) []models.Named {
	out := make([]models.Named, 0, len(list))
	for _, d := range list {
		out = append(out, models.Named{Id: d.Id, Name: name(d.Values)})
	}
	return out
}

// unsavedNames — id → имя черновиков, у которых нет записанного узла (цели ссылок по id).
func unsavedNames[V models.DraftValues](list []*Draft[V], written func(uuid.UUID) bool, name func(V) string) map[uuid.UUID]string {
	out := map[uuid.UUID]string{}
	for _, d := range list {
		if !written(d.Id) {
			out[d.Id] = name(d.Values)
		}
	}
	return out
}

func hasError(errs models.FieldErrors, name string) bool {
	for _, e := range errs {
		if e.Name == name {
			return true
		}
	}
	return false
}

func entityName(v models.EntityValues) string         { return v.Name }
func controllerName(v models.ControllerValues) string { return v.Name }
func columnName(v models.AttributeValues) string      { return v.NameDb }
func endpointName(v models.EndpointValues) string     { return v.Name }
func dtoName(v models.DtoValues) string               { return v.Name }

// ServiceErrors — ошибки сервиса id: имя занято сервисом или черновиком сервиса того же набора.
func (r *Repository) ServiceErrors(id uuid.UUID, v models.ServiceValues) (models.FieldErrors, error) {
	root, err := r.Root(v.Template)
	if err != nil {
		return nil, err
	}
	services, err := root.Services()
	if err != nil {
		return nil, err
	}
	var siblings []models.Named
	for _, s := range services {
		siblings = append(siblings, models.Named{Id: s.Id(), Name: s.Name()})
	}
	for _, d := range r.serviceDrafts.items {
		if dRoot, err := r.Root(d.Values.Template); err == nil && dRoot == root {
			siblings = append(siblings, models.Named{Id: d.Id, Name: d.Values.Name})
		}
	}

	return append(v.Validate(), models.TakenName("name", v.Name, id, siblings, strcase.ToKebab, "service '%s' already exists")...), nil
}

// EntityErrors — ошибки таблицы id сервиса parentId (записанного или черновика).
func (r *Repository) EntityErrors(parentId, id uuid.UUID, v models.EntityValues) (models.FieldErrors, error) {
	siblings := draftNames(r.entityDrafts.children(parentId), entityName)
	if s, ok := r.services[parentId]; ok {
		entities, err := s.Entities()
		if err != nil {
			return nil, err
		}
		for _, e := range entities {
			siblings = append(siblings, models.Named{Id: e.Id(), Name: e.Name()})
		}
	}

	errs := append(v.Validate(), models.TakenName("name", v.Name, id, siblings, strcase.ToKebab, "table '%s' already exists")...)
	columnErrs, err := r.linkDraftErrors(id, v)
	if err != nil {
		return nil, err
	}
	errs = append(errs, columnErrs...)
	refs := linkRefs(v)
	if len(refs) == 0 || hasError(errs, "link_tables") {
		return errs, nil
	}
	written, drafts, err := r.tableTargets(parentId)
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		errs = append(errs, models.RefErrors(ref.field, ref.target, "table", written, drafts)...)
	}

	return errs, nil
}

// linkDraftErrors — связующие колонки незаписанной таблицы id — её FK-черновики без ошибок:
// они пишутся вместе с таблицей. Колонки записанной таблицы проверяет писатель.
func (r *Repository) linkDraftErrors(id uuid.UUID, v models.EntityValues) (models.FieldErrors, error) {
	if _, written := r.entities[id]; written {
		return nil, nil
	}
	for _, columnId := range v.LinkColumns {
		d := r.attrDrafts.find(columnId)
		if d == nil || d.ParentId != id || d.Values.Type.Name != typeconv.ColumnFk || d.Values.FkTable == "" {
			return models.FieldErrors{{Name: "link_columns", Message: "link column is not a foreign key"}}, nil
		}
		errs, err := r.AttributeErrors(id, columnId, d.Values)
		if err != nil {
			return nil, err
		}
		if len(errs) > 0 {
			return models.FieldErrors{{Name: "link_columns", Message: fmt.Sprintf("column '%s': %s", d.Values.NameDb, errs[0].Message)}}, nil
		}
	}

	return nil, nil
}

type fieldRef struct{ field, target string }

// linkRefs — цели, запись которых ждёт таблица: таблицы новых связующих колонок.
func linkRefs(v models.EntityValues) []fieldRef {
	var refs []fieldRef
	for i, target := range v.LinkTables {
		refs = append(refs, fieldRef{fmt.Sprintf("link_tables[%d]", i), target})
	}

	return refs
}

// tableTargets — цели ссылок на таблицы сервиса: имена записанных таблиц и id → имя незаписанных черновиков.
func (r *Repository) tableTargets(serviceId uuid.UUID) ([]string, map[uuid.UUID]string, error) {
	var written []string
	if s, ok := r.services[serviceId]; ok {
		entities, err := s.Entities()
		if err != nil {
			return nil, nil, err
		}
		for _, e := range entities {
			written = append(written, e.NameDb())
		}
	}
	isWritten := func(id uuid.UUID) bool { _, ok := r.entities[id]; return ok }

	return written, unsavedNames(r.entityDrafts.children(serviceId), isWritten, entityName), nil
}

// ControllerErrors — ошибки контроллера id сервиса parentId.
func (r *Repository) ControllerErrors(parentId, id uuid.UUID, v models.ControllerValues) (models.FieldErrors, error) {
	siblings, err := r.controllerSiblings(parentId)
	if err != nil {
		return nil, err
	}

	return append(v.Validate(), models.TakenName("name", v.Name, id, siblings, strcase.ToSnake, "controller '%s' already exists")...), nil
}

func (r *Repository) controllerSiblings(serviceId uuid.UUID) ([]models.Named, error) {
	siblings := draftNames(r.controllerDrafts.children(serviceId), controllerName)
	if s, ok := r.services[serviceId]; ok {
		controllers, err := s.Controllers()
		if err != nil {
			return nil, err
		}
		for _, c := range controllers {
			siblings = append(siblings, models.Named{Id: c.Id(), Name: c.Name()})
		}
	}
	return siblings, nil
}

// AttributeErrors — ошибки колонки id таблицы parentId: имя и FK-таблица (имя записанной
// таблицы сервиса или id черновика таблицы).
func (r *Repository) AttributeErrors(parentId, id uuid.UUID, v models.AttributeValues) (models.FieldErrors, error) {
	siblings := draftNames(r.attrDrafts.children(parentId), columnName)
	if e, ok := r.entities[parentId]; ok {
		attrs, err := e.Attributes()
		if err != nil {
			return nil, err
		}
		for _, a := range attrs {
			siblings = append(siblings, models.Named{Id: a.Id(), Name: a.NameDb()})
		}
	}
	errs := append(v.Validate(), models.TakenName("name_db", v.NameDb, id, siblings, strcase.ToSnake, "column '%s' already exists")...)
	errs = append(errs, r.primaryKeyErrors(id, v)...)
	if v.Type.Name != typeconv.ColumnFk || hasError(errs, "fk_table") {
		return errs, nil
	}
	written, drafts, err := r.tableTargets(r.parentOf(parentId))
	if err != nil {
		return nil, err
	}

	return append(errs, models.RefErrors("fk_table", v.FkTable, "table", written, drafts)...), nil
}

// primaryKeyErrors — флаг PK не меняется: у записанной колонки он прежний, новая колонка — не PK,
// строка PK незаписанной таблицы — всегда PK.
func (r *Repository) primaryKeyErrors(id uuid.UUID, v models.AttributeValues) models.FieldErrors {
	was := v.PkRow
	attr, written := r.attributes[id]
	if written {
		was = attr.PrimaryKey()
	}
	switch {
	case v.PrimaryKey == was:
		return nil
	case !written && v.PrimaryKey:
		return models.FieldErrors{{Name: "primary_key", Message: "new column can not be primary key"}}
	}

	return models.FieldErrors{{Name: "primary_key", Message: "flag can not be changed"}}
}

// EndpointErrors — ошибки endpoint id контроллера parentId: имя занято endpoint (в сервисе
// с общими типами — во всём сервисе) или DTO-типом контроллера (одно имя Go-типа).
func (r *Repository) EndpointErrors(parentId, id uuid.UUID, v models.EndpointValues) (models.FieldErrors, error) {
	scope, err := r.endpointScope(parentId)
	if err != nil {
		return nil, err
	}
	var siblings []models.Named
	for _, cid := range scope {
		names, err := r.endpointSiblings(cid)
		if err != nil {
			return nil, err
		}
		siblings = append(siblings, names...)
	}
	taken := models.TakenName("name", v.Name, id, siblings, strcase.ToSnake, "endpoint '%s' already exists")
	if taken == nil {
		dtos, err := r.dtoSiblings(parentId)
		if err != nil {
			return nil, err
		}
		taken = models.TakenName("name", v.Name, id, dtos, strcase.ToSnake, "DTO type '%s' already exists")
	}

	return append(v.Validate(), taken...), nil
}

// endpointScope — контроллеры, среди endpoint которых имя должно быть уникально.
func (r *Repository) endpointScope(controllerId uuid.UUID) ([]uuid.UUID, error) {
	s, ok := r.services[r.parentOf(controllerId)]
	if !ok || !s.SharedTypes() {
		return []uuid.UUID{controllerId}, nil
	}
	controllers, err := r.controllerSiblings(s.Id())
	if err != nil {
		return nil, err
	}
	scope := make([]uuid.UUID, 0, len(controllers))
	for _, c := range controllers {
		scope = append(scope, c.Id)
	}
	return scope, nil
}

func (r *Repository) endpointSiblings(controllerId uuid.UUID) ([]models.Named, error) {
	siblings := draftNames(r.endpointDrafts.children(controllerId), endpointName)
	if c, ok := r.controllers[controllerId]; ok {
		endpoints, err := c.Endpoints()
		if err != nil {
			return nil, err
		}
		for _, e := range endpoints {
			siblings = append(siblings, models.Named{Id: e.Id(), Name: e.Name()})
		}
	}
	return siblings, nil
}

func (r *Repository) dtoSiblings(controllerId uuid.UUID) ([]models.Named, error) {
	siblings := draftNames(r.dtoDrafts.children(controllerId), dtoName)
	if c, ok := r.controllers[controllerId]; ok {
		dtos, err := c.Dtos()
		if err != nil {
			return nil, err
		}
		for _, d := range dtos {
			siblings = append(siblings, models.Named{Id: d.Id(), Name: d.Name()})
		}
	}
	return siblings, nil
}

// DtoErrors — ошибки DTO-типа id контроллера parentId: имя не скаляр и не занято DTO-типом
// или endpoint контроллера.
func (r *Repository) DtoErrors(parentId, id uuid.UUID, v models.DtoValues) (models.FieldErrors, error) {
	errs := v.Validate()
	if snake := strcase.ToSnake(v.Name); typeconv.IsScalar(snake) {
		return append(errs, models.FieldError{Name: "name", Message: fmt.Sprintf("'%s' is a scalar type name", snake)}), nil
	}
	endpoints, err := r.endpointSiblings(parentId)
	if err != nil {
		return nil, err
	}
	taken := models.TakenName("name", v.Name, id, endpoints, strcase.ToSnake, "endpoint '%s' already exists")
	if taken == nil {
		dtos, err := r.dtoSiblings(parentId)
		if err != nil {
			return nil, err
		}
		taken = models.TakenName("name", v.Name, id, dtos, strcase.ToSnake, "DTO type '%s' already exists")
	}

	return append(errs, taken...), nil
}

// FieldErrorsOf — ошибки поля id родителя parentId (endpoint или DTO-тип): имя занято в своей
// части (полями, черновиками, параметрами path черновика endpoint), тип — скаляр, имя
// записанного DTO-типа контроллера или id черновика DTO.
func (r *Repository) FieldErrorsOf(parentId, id uuid.UUID, v models.FieldValues) (models.FieldErrors, error) {
	taken, err := r.fieldNames(parentId, id, v.Part)
	if err != nil {
		return nil, err
	}
	errs := v.Validate()
	if v.Name != "" && taken[strcase.ToSnake(v.Name)] {
		errs = append(errs, models.FieldError{Name: "name", Message: fmt.Sprintf("field '%s' already exists", strcase.ToSnake(v.Name))})
	}
	if typeconv.IsScalar(v.Type.Name) || hasError(errs, "type") {
		return errs, nil
	}

	controllerId := r.parentOf(parentId)
	var written []string
	if c, ok := r.controllers[controllerId]; ok {
		dtos, err := c.Dtos()
		if err != nil {
			return nil, err
		}
		for _, d := range dtos {
			written = append(written, d.Name())
		}
	}
	isWritten := func(id uuid.UUID) bool { _, ok := r.dtos[id]; return ok }
	drafts := unsavedNames(r.dtoDrafts.children(controllerId), isWritten, dtoName)

	return append(errs, models.RefErrors("type", v.Type.Name, "DTO type", written, drafts)...), nil
}

// parentOf — id родителя таблицы, контроллера, endpoint или DTO-типа (записанного или черновика).
func (r *Repository) parentOf(id uuid.UUID) uuid.UUID {
	if e, ok := r.entities[id]; ok {
		return e.Service().Id()
	}
	if c, ok := r.controllers[id]; ok {
		return c.Service().Id()
	}
	if e, ok := r.endpoints[id]; ok {
		return e.Controller().Id()
	}
	if d, ok := r.dtos[id]; ok {
		return d.Controller().Id()
	}
	for _, store := range r.draftStores() {
		if p, ok := store.parent(id); ok {
			return p
		}
	}
	return uuid.Nil
}
