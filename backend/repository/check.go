package repository

import (
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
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
func fieldName(v models.FieldValues) string           { return v.Name }

// ServiceErrors — ошибки сервиса id: имя занято сервисом или черновиком сервиса того же набора.
func (r *Repositories) ServiceErrors(id uuid.UUID, v models.ServiceValues) (models.FieldErrors, error) {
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
func (r *Repositories) EntityErrors(parentId, id uuid.UUID, v models.EntityValues) (models.FieldErrors, error) {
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
func (r *Repositories) linkDraftErrors(id uuid.UUID, v models.EntityValues) (models.FieldErrors, error) {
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
func (r *Repositories) tableTargets(serviceId uuid.UUID) ([]string, map[uuid.UUID]string, error) {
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
func (r *Repositories) ControllerErrors(parentId, id uuid.UUID, v models.ControllerValues) (models.FieldErrors, error) {
	siblings, err := r.controllerSiblings(parentId)
	if err != nil {
		return nil, err
	}

	return append(v.Validate(), models.TakenName("name", v.Name, id, siblings, strcase.ToSnake, "controller '%s' already exists")...), nil
}

func (r *Repositories) controllerSiblings(serviceId uuid.UUID) ([]models.Named, error) {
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
func (r *Repositories) AttributeErrors(parentId, id uuid.UUID, v models.AttributeValues) (models.FieldErrors, error) {
	siblings, err := r.columnNames(parentId)
	if err != nil {
		return nil, err
	}
	errs := append(v.Validate(), models.TakenName("name_db", v.NameDb, id, siblings, strcase.ToSnake, "column '%s' already exists")...)
	errs = append(errs, r.primaryKeyErrors(id, v)...)
	var refErrs models.FieldErrors
	switch {
	case v.Type.Name == typeconv.ColumnEk && !hasError(errs, "ek_service") && !hasError(errs, "ek_table"):
		refErrs, err = r.ekErrors(parentId, v)
	case v.Type.Name == typeconv.ColumnFk && !hasError(errs, "fk_table"):
		refErrs, err = r.fkErrors(parentId, v)
	}
	if err != nil {
		return nil, err
	}

	return append(errs, refErrs...), nil
}

// columnNames — колонки таблицы id, черновики и записанные.
func (r *Repositories) columnNames(id uuid.UUID) ([]models.Named, error) {
	names := draftNames(r.attrDrafts.children(id), columnName)
	e, ok := r.entities[id]
	if !ok {
		return names, nil
	}
	attrs, err := e.Attributes()
	for _, a := range attrs {
		names = append(names, models.Named{Id: a.Id(), Name: a.NameDb()})
	}

	return names, err
}

// fkErrors — таблица-цель колонки FK есть в сервисе таблицы parentId.
func (r *Repositories) fkErrors(parentId uuid.UUID, v models.AttributeValues) (models.FieldErrors, error) {
	written, drafts, err := r.tableTargets(r.parentOf(parentId))
	if err != nil {
		return nil, err
	}

	return models.RefErrors("fk_table", v.FkTable, "table", written, drafts), nil
}

// primaryKeyErrors — флаг PK не меняется: у записанной колонки он прежний, новая колонка — не PK,
// строка PK незаписанной таблицы — всегда PK.
func (r *Repositories) primaryKeyErrors(id uuid.UUID, v models.AttributeValues) models.FieldErrors {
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

// EndpointErrors — ошибки endpoint id контроллера или клиента parentId: имя занято, выбранные Dto не записаны
// или не найдены. Тип из кода, которого в разделе нет, остаётся ошибкой, пока не выбран Dto: иначе
// правка другого поля молча заменила бы его на http.Empty. У метода клиента к сервису меняются только
// таймаут и повторы.
func (r *Repositories) EndpointErrors(parentId, id uuid.UUID, v models.EndpointValues) (models.FieldErrors, error) {
	if r.isSourced(parentId) {
		return v.CallErrors(), nil
	}
	siblings, err := r.endpointSiblings(parentId)
	if err != nil {
		return nil, err
	}
	errs := append(v.Validate(), models.TakenName("name", v.Name, id, siblings, r.endpointNameForm(parentId), "endpoint '%s' already exists")...)

	unknown, err := r.unknownTypes(id)
	if err != nil {
		return nil, err
	}
	for _, ref := range []struct {
		section models.Section
		field   string
		dto     uuid.UUID
	}{
		{models.SectionRequest, "request_id", v.Request},
		{models.SectionResponse, "response_id", v.Response},
	} {
		refErrs, err := r.dtoRefErrors(ref.field, r.areaOf(parentId), ref.section, ref.dto)
		if err != nil {
			return nil, err
		}
		errs = append(errs, refErrs...)
		for _, e := range unknown {
			if e.Name == ref.field && ref.dto == uuid.Nil {
				errs = append(errs, e)
			}
		}
	}

	return errs, nil
}

// unknownTypes — ошибки типов Request и Response записанного endpoint id, которых нет в разделах.
func (r *Repositories) unknownTypes(id uuid.UUID) (models.FieldErrors, error) {
	e, ok := r.endpoints[id]
	if !ok {
		return nil, nil
	}
	_, err := e.Values()

	return fieldErrors(err)
}

// fieldErrors отделяет ошибки полей от остальных.
func fieldErrors(err error) (models.FieldErrors, error) {
	var errs models.FieldErrors
	if errors.As(err, &errs) {
		return errs, nil
	}
	return nil, err
}

func (r *Repositories) endpointSiblings(ownerId uuid.UUID) ([]models.Named, error) {
	siblings := draftNames(r.endpointDrafts.children(ownerId), endpointName)
	endpoints, err := r.ownedEndpoints(ownerId)
	if err != nil {
		return nil, err
	}
	for _, e := range endpoints {
		siblings = append(siblings, models.Named{Id: e.Id(), Name: e.Name()})
	}

	return siblings, nil
}

// ownedEndpoints — записанные endpoint контроллера или методы клиента id в порядке кода.
func (r *Repositories) ownedEndpoints(id uuid.UUID) ([]*models.Endpoint, error) {
	if c, ok := r.controllers[id]; ok {
		return c.Endpoints()
	}
	if c, ok := r.clients[id]; ok {
		return c.Endpoints()
	}

	return nil, nil
}

// endpointNameForm — запись имён, в которой они не должны совпасть: методы клиента — в одном struct Go,
// где get_2 и get2 — одно имя.
func (r *Repositories) endpointNameForm(ownerId uuid.UUID) func(string) string {
	if r.isManual(ownerId) {
		return models.SnakeName
	}

	return strcase.ToSnake
}

// DtoFileErrors — ошибки файла Dto id сервиса parentId. Имя файла черновика контроллера проверяется
// у контроллера, а совпадение с существующим файлом до записи — не ошибка (№38).
func (r *Repositories) DtoFileErrors(parentId, id uuid.UUID, v models.DtoFileValues) (models.FieldErrors, error) {
	if v.Owner != uuid.Nil {
		return nil, nil
	}
	var siblings []models.Named
	for _, d := range r.fileDrafts.children(parentId) {
		if d.Values.Section == v.Section {
			siblings = append(siblings, models.Named{Id: d.Id, Name: d.Values.Name})
		}
	}
	if s, ok := r.services[parentId]; ok {
		files, err := s.DtoFiles(v.Section)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			siblings = append(siblings, models.Named{Id: f.Id(), Name: f.Name()})
		}
	}

	return append(v.Validate(), models.TakenName("name", v.Name, id, siblings, models.SnakeName, "file '%s' already exists in "+string(v.Section))...), nil
}

// DtoErrors — ошибки Dto id файла parentId: имя свободно во всём разделе — среди записанных имён и
// имён черновиков (№37).
func (r *Repositories) DtoErrors(parentId, id uuid.UUID, v models.DtoValues) (models.FieldErrors, error) {
	areaId, section, _ := r.filePlace(parentId)
	return r.dtoNameErrors(areaId, section, id, v)
}

func (r *Repositories) dtoNameErrors(areaId uuid.UUID, section models.Section, id uuid.UUID, v models.DtoValues) (models.FieldErrors, error) {
	errs := v.Validate()
	if len(errs) > 0 {
		return errs, nil
	}
	written, drafts, err := r.sectionDtos(areaId, section)
	if err != nil {
		return nil, err
	}
	var others []string
	for _, d := range written {
		if d.Id() != id {
			others = append(others, d.Name())
		}
	}
	for _, d := range drafts {
		if d.Id != id {
			others = append(others, d.Values.Name)
		}
	}

	return fieldErrors(r.checkDtoNameFree(areaId, section, models.SnakeName(v.Name), others))
}

// sectionDtos — записанные Dto раздела section области areaId и черновики Dto в её файлах.
func (r *Repositories) sectionDtos(areaId uuid.UUID, section models.Section) ([]*models.Dto, []*Draft[models.DtoValues], error) {
	var drafts []*Draft[models.DtoValues]
	for _, d := range r.dtoDrafts.items {
		if a, sec, ok := r.filePlace(d.ParentId); ok && a == areaId && sec == section {
			drafts = append(drafts, d)
		}
	}
	area := r.area(areaId)
	if area == nil {
		return nil, drafts, nil
	}
	written, err := area.Dtos(section)

	return written, drafts, err
}

// dtoRefErrors — ошибки ссылки field на Dto id раздела section области areaId.
func (r *Repositories) dtoRefErrors(field string, areaId uuid.UUID, section models.Section, id uuid.UUID) (models.FieldErrors, error) {
	written, drafts, err := r.sectionDtos(areaId, section)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(written))
	for _, d := range written {
		ids = append(ids, d.Id())
	}
	isWritten := func(id uuid.UUID) bool { return slices.Contains(ids, id) }

	return models.DtoRefErrors(field, section, id, ids, unsavedNames(drafts, isWritten, dtoName)), nil
}

// FieldErrorsOf — ошибки поля id Dto parentId: имя занято в этом Dto, выбранный Dto не записан, не
// найден или замыкает круг (№31).
func (r *Repositories) FieldErrorsOf(parentId, id uuid.UUID, v models.FieldValues) (models.FieldErrors, error) {
	siblings := draftNames(r.fieldDrafts.children(parentId), fieldName)
	if d, ok := r.dtos[parentId]; ok {
		fields, err := d.Fields()
		if err != nil {
			return nil, err
		}
		for _, f := range fields {
			siblings = append(siblings, models.Named{Id: f.Id(), Name: f.Name()})
		}
	}
	errs := append(v.Validate(), models.TakenName("name", v.Name, id, siblings, strcase.ToSnake, "field '%s' already exists")...)
	if v.Type.Name != typeconv.Object {
		return errs, nil
	}

	areaId, section, _ := r.filePlace(r.dtoFile(parentId))
	refErrs, err := r.dtoRefErrors("dto_id", areaId, section, v.Type.Dto)
	if err != nil {
		return nil, err
	}
	errs = append(errs, refErrs...)
	recursive, err := r.recursive(areaId, section, models.DtoRef{
		Field: id, From: parentId, To: v.Type.Dto, Indirect: v.Type.Array || v.Type.Optional,
	})
	if err != nil || !recursive {
		return errs, err
	}
	name := r.dtoNameOf(parentId)
	recursion, err := fieldErrors(models.RecursiveField(name))

	return append(errs, recursion...), err
}

// recursive — поле ref замыкает круг вместе с записанными полями раздела, а незаписанное — и с
// черновиками полей. Записанному полю чужие черновики править не мешают: ошибка — у них.
func (r *Repositories) recursive(areaId uuid.UUID, section models.Section, ref models.DtoRef) (bool, error) {
	refs := []models.DtoRef{ref}
	if area := r.area(areaId); area != nil {
		written, err := area.DtoRefs(section)
		if err != nil {
			return false, err
		}
		for _, w := range written {
			if w.Field != ref.Field {
				refs = append(refs, w)
			}
		}
	}
	if _, isWritten := r.fields[ref.Field]; !isWritten {
		for _, d := range r.fieldDrafts.items {
			if t := d.Values.Type; t.Name == typeconv.Object {
				refs = append(refs, models.DtoRef{Field: d.Id, From: d.ParentId, To: t.Dto, Indirect: t.Array || t.Optional})
			}
		}
	}

	return models.RecursiveFields(refs)[ref.Field], nil
}

// dtoNameOf — имя Dto id: черновика, если он есть, иначе записанное.
func (r *Repositories) dtoNameOf(id uuid.UUID) string {
	if d := r.dtoDrafts.find(id); d != nil {
		return d.Values.Name
	}
	if d, ok := r.dtos[id]; ok {
		return d.Name()
	}
	return ""
}

// parentOf — id родителя таблицы или контроллера (записанного или черновика).
func (r *Repositories) parentOf(id uuid.UUID) uuid.UUID {
	if e, ok := r.entities[id]; ok {
		return e.Service().Id()
	}
	if c, ok := r.controllers[id]; ok {
		return c.Service().Id()
	}
	if d := r.entityDrafts.find(id); d != nil {
		return d.ParentId
	}
	if d := r.controllerDrafts.find(id); d != nil {
		return d.ParentId
	}
	return uuid.Nil
}
