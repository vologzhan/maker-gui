package repository

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// Draft — сущность, у которой не заполнены обязательные поля: живёт только
// в памяти (FAQ 13, 28), хранит id, id родителя и последние значения.
type Draft[V models.DraftValues] struct {
	Id       uuid.UUID
	ParentId uuid.UUID
	Values   V
}

// drafts — черновики одного вида в порядке создания.
type drafts[V models.DraftValues] struct {
	items []*Draft[V]
}

func (d *drafts[V]) find(id uuid.UUID) *Draft[V] {
	for _, item := range d.items {
		if item.Id == id {
			return item
		}
	}
	return nil
}

func (d *drafts[V]) save(id, parentId uuid.UUID, values V) {
	if item := d.find(id); item != nil {
		item.Values = values
		return
	}
	d.items = append(d.items, &Draft[V]{id, parentId, values})
}

func (d *drafts[V]) remove(id uuid.UUID) bool {
	n := len(d.items)
	d.items = slices.DeleteFunc(d.items, func(item *Draft[V]) bool { return item.Id == id })
	return len(d.items) != n
}

// children — черновики родителя в порядке создания.
func (d *drafts[V]) children(parentId uuid.UUID) []*Draft[V] {
	var out []*Draft[V]
	for _, item := range d.items {
		if item.ParentId == parentId {
			out = append(out, item)
		}
	}
	return out
}

// keepParents отбрасывает черновики, чей родитель исчез.
func (d *drafts[V]) keepParents(alive map[uuid.UUID]bool) {
	d.items = slices.DeleteFunc(d.items, func(item *Draft[V]) bool { return !alive[item.ParentId] })
}

func (r *Repository) AttributeDraft(id uuid.UUID) *Draft[models.AttributeValues] {
	return r.attrDrafts.find(id)
}

func (r *Repository) EndpointDraft(id uuid.UUID) *Draft[models.EndpointValues] {
	return r.endpointDrafts.find(id)
}

func (r *Repository) FieldDraft(id uuid.UUID) *Draft[models.FieldValues] {
	return r.fieldDrafts.find(id)
}

// DeleteDraft удаляет черновик любого вида; false — черновика с таким id нет.
func (r *Repository) DeleteDraft(id uuid.UUID) bool {
	if r.attrDrafts.remove(id) || r.endpointDrafts.remove(id) || r.fieldDrafts.remove(id) {
		r.forget(id)
		return true
	}
	return false
}

// requiredError — у настоящего узла нельзя очистить обязательные поля.
func requiredError(missing []string) error {
	return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%v: required", missing))
}

// PutAttribute создаёт (parentId — id таблицы) или изменяет (parentId == uuid.Nil)
// колонку. Пока не заполнены обязательные поля, колонка — черновик и результат nil;
// когда заполнены — создаётся колонка с тем же id (записать на диск — Flush сервиса).
func (r *Repository) PutAttribute(parentId, id uuid.UUID, v models.AttributeValues) (*models.Attribute, error) {
	link, pkRow, err := r.attributeRole(id)
	if err != nil {
		return nil, err
	}
	v.Link, v.PkRow = link, pkRow
	if err := v.Check(); err != nil {
		return nil, err
	}
	if e, err := r.m2mPkRow(parentId, id, v); e != nil || err != nil {
		if err != nil {
			return nil, err
		}
		return r.putPkRow(e, id, v)
	}
	if attr, ok := r.attributes[id]; ok {
		if attr.PrimaryKey() != v.PrimaryKey {
			return nil, echo.NewHTTPError(http.StatusBadRequest, "primary_key: flag can not be changed")
		}
		if m := v.Missing(); len(m) > 0 {
			// FK без таблицы у записанной колонки — черновик поверх файла (FAQ 44): файл не меняется
			if v.Type.Name != typeconv.ColumnFk {
				return nil, requiredError(m)
			}
			r.attrDrafts.save(id, attr.Entity().Id(), v)
			return nil, nil
		}
		if err := attr.Entity().ResolveFk(&v); err != nil {
			return nil, err
		}
		if err := r.attributeName(attr.Entity(), id, &v); err != nil {
			return nil, err
		}
		if err := attr.Update(v); err != nil {
			return nil, err
		}
		r.attrDrafts.remove(id)

		return attr, nil
	}

	entity, err := r.attributeParent(parentId, id)
	if err != nil {
		return nil, err
	}
	parentId = entity.Id()

	if v.PrimaryKey {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "primary_key: new column can not be primary key")
	}
	if err := entity.ResolveFk(&v); err != nil {
		return nil, err
	}
	if err := r.attributeName(entity, id, &v); err != nil {
		return nil, err
	}

	if len(v.Missing()) > 0 {
		r.attrDrafts.save(id, parentId, v)
		return nil, nil
	}

	attr, err := models.NewAttribute(entity, id, v)
	if err != nil {
		return nil, err
	}
	r.attrDrafts.remove(id)
	r.CreateAttribute(attr)

	return attr, nil
}

// AttributeService — сервис колонки, её черновика или новой колонки (parentId — как в PutAttribute).
func (r *Repository) AttributeService(parentId, id uuid.UUID) (*models.Service, error) {
	if attr, ok := r.attributes[id]; ok {
		return attr.Entity().Service(), nil
	}
	entity, err := r.attributeParent(parentId, id)
	if err != nil {
		return nil, err
	}

	return entity.Service(), nil
}

// attributeParent — таблица черновика колонки id, связка виртуальной строки PK
// или таблица parentId для новой колонки.
func (r *Repository) attributeParent(parentId, id uuid.UUID) (*models.Entity, error) {
	if r.attrDrafts.find(id) == nil {
		if e, err := r.pkRowEntity(id); e != nil || err != nil {
			return e, err
		}
	}
	parentId, err := draftParent(r.attrDrafts.find(id), parentId)
	if err != nil {
		return nil, err
	}

	return r.Entity(parentId)
}

// PutEndpoint — как PutAttribute, родитель — контроллер.
func (r *Repository) PutEndpoint(parentId, id uuid.UUID, v models.EndpointValues) (*models.Endpoint, error) {
	if e, ok := r.endpoints[id]; ok {
		if m := v.Missing(); len(m) > 0 {
			return nil, requiredError(m)
		}
		if err := e.Update(v.Name, v.Method, v.Path); err != nil {
			return nil, err
		}
		// path-поля могли появиться или исчезнуть
		return e, r.resyncFields(e)
	}

	draft := r.endpointDrafts.find(id)
	if draft != nil {
		v.Path = models.FollowEndpointPath(draft.Values.Name, draft.Values.Path, v.Name, v.Path)
	}
	parentId, err := draftParent(draft, parentId)
	if err != nil {
		return nil, err
	}
	controller, err := r.Controller(parentId)
	if err != nil {
		return nil, err
	}

	if len(v.Missing()) > 0 {
		r.endpointDrafts.save(id, parentId, v)
		return nil, nil
	}

	e, err := models.NewEndpoint(controller, id, v.Name, v.Method, v.Path)
	if err != nil {
		return nil, err
	}
	r.endpointDrafts.remove(id)
	r.CreateEndpoint(e)

	if err := r.resyncFields(e); err != nil {
		return nil, err
	}
	r.promoteFieldDrafts(e)

	return e, nil
}

// promoteFieldDrafts делает готовые черновики полей нового endpoint настоящими
// полями. Поле, которое создать не удалось (имя совпало с path-полем, DTO-тип
// удалён), остаётся черновиком: ошибку покажет следующее сохранение поля, а
// endpoint создаётся всё равно (решение планировщика 2).
func (r *Repository) promoteFieldDrafts(e *models.Endpoint) {
	for _, d := range r.fieldDrafts.children(e.Id()) {
		if len(d.Values.Missing()) > 0 {
			continue
		}
		f, err := models.NewEndpointField(e, d.Values.Part, d.Id, d.Values.Name, d.Values.Type, d.Values.Source)
		if err != nil {
			continue
		}
		r.fieldDrafts.remove(d.Id)
		r.CreateField(f)
	}
}

// PutField — как PutAttribute, родитель — endpoint (part request/response) или
// DTO-тип (part dto). При изменении часть берётся из существующего поля.
func (r *Repository) PutField(parentId, id uuid.UUID, v models.FieldValues) (*models.Field, error) {
	if f, ok := r.fields[id]; ok {
		v.Part = f.Part()
		if m := v.Missing(); len(m) > 0 {
			return nil, requiredError(m)
		}
		if err := r.fieldName(f.ParentId(), id, &v); err != nil {
			return nil, err
		}
		return f, f.Update(v.Name, v.Type, v.Source)
	}

	draft := r.fieldDrafts.find(id)
	if draft != nil {
		v.Part = draft.Values.Part
	}
	parentId, err := draftParent(draft, parentId)
	if err != nil {
		return nil, err
	}
	if err := r.fieldName(parentId, id, &v); err != nil {
		return nil, err
	}

	if endpoint := r.endpointDrafts.find(parentId); endpoint != nil {
		return nil, r.putEndpointDraftField(endpoint, id, v)
	}

	create, err := r.fieldCreator(parentId, v.Part)
	if err != nil {
		return nil, err
	}

	if len(v.Missing()) > 0 {
		r.fieldDrafts.save(id, parentId, v)
		return nil, nil
	}

	f, err := create(id, v)
	if err != nil {
		return nil, err
	}
	r.fieldDrafts.remove(id)
	r.CreateField(f)

	return f, nil
}

// putEndpointDraftField сохраняет поле черновика endpoint. Оно остаётся черновиком,
// даже когда всё заполнено: настоящим его делает только превращение endpoint
// (promoteFieldDrafts), до этого у поля нет узла-родителя (FAQ 8).
func (r *Repository) putEndpointDraftField(endpoint *Draft[models.EndpointValues], id uuid.UUID, v models.FieldValues) error {
	controller, err := r.Controller(endpoint.ParentId)
	if err != nil {
		return err
	}
	if err := models.CheckEndpointDraftField(controller, endpoint.Values.Path, v); err != nil {
		return err
	}
	for _, d := range r.fieldDrafts.children(endpoint.Id) {
		if d.Id != id && d.Values.Part == v.Part && strcase.ToSnake(d.Values.Name) == strcase.ToSnake(v.Name) {
			return models.FieldNameTaken(v.Name)
		}
	}

	r.fieldDrafts.save(id, endpoint.Id, v)

	return nil
}

// fieldName заменяет пустое имя поля именем по умолчанию, свободным среди полей,
// черновиков и параметров path той же части родителя. Заданное имя проверяют
// создание и изменение поля.
func (r *Repository) fieldName(parentId, id uuid.UUID, v *models.FieldValues) error {
	name, err := models.OrDefaultName(v.Name, models.DefaultFieldName, func(name string) error {
		taken, err := r.fieldNames(parentId, id, v.Part)
		if err != nil || !taken[strcase.ToSnake(name)] {
			return err
		}
		return models.FieldNameTaken(name)
	})
	v.Name = name

	return err
}

// fieldNames — имена, занятые в части родителя, кроме поля self: поля, черновики,
// параметры path черновика endpoint.
func (r *Repository) fieldNames(parentId, self uuid.UUID, part models.Part) (map[string]bool, error) {
	taken := map[string]bool{}

	fields, err := r.partFields(parentId, part)
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		if f.Id() != self {
			taken[f.Name()] = true
		}
	}

	for _, d := range r.fieldDrafts.children(parentId) {
		if d.Id != self && d.Values.Part == part {
			taken[strcase.ToSnake(d.Values.Name)] = true
		}
	}

	if e := r.endpointDrafts.find(parentId); e != nil && part == models.PartRequest {
		for _, p := range typeconv.PathParams(e.Values.Path) {
			taken[p] = true
		}
	}

	return taken, nil
}

// partFields — поля части прочитанного родителя; у черновика endpoint полей нет.
func (r *Repository) partFields(parentId uuid.UUID, part models.Part) ([]*models.Field, error) {
	if d, ok := r.dtos[parentId]; ok {
		return d.Fields()
	}

	e, ok := r.endpoints[parentId]
	switch {
	case !ok:
		return nil, nil
	case part == models.PartResponse:
		return e.Response()
	}

	return e.Request()
}

// fieldCreator — функция создания поля у родителя; ошибка, если родителя нет
// или часть ему не подходит.
func (r *Repository) fieldCreator(parentId uuid.UUID, part models.Part) (func(uuid.UUID, models.FieldValues) (*models.Field, error), error) {
	if part == models.PartDto {
		dto, err := r.Dto(parentId)
		if err != nil {
			return nil, err
		}
		return func(id uuid.UUID, v models.FieldValues) (*models.Field, error) {
			return models.NewDtoField(dto, id, v.Name, v.Type)
		}, nil
	}

	e, err := r.Endpoint(parentId)
	if err != nil {
		return nil, err
	}
	return func(id uuid.UUID, v models.FieldValues) (*models.Field, error) {
		return models.NewEndpointField(e, v.Part, id, v.Name, v.Type, v.Source)
	}, nil
}

// draftParent — родитель черновика: при изменении — из черновика, при создании — из запроса.
func draftParent[V models.DraftValues](draft *Draft[V], parentId uuid.UUID) (uuid.UUID, error) {
	if draft != nil {
		return draft.ParentId, nil
	}
	if parentId == uuid.Nil {
		return uuid.Nil, echo.NewHTTPError(http.StatusNotFound, "node not found")
	}
	return parentId, nil
}

// resyncFields заново регистрирует поля endpoint: синхронизация с path
// создаёт и удаляет path-поля.
func (r *Repository) resyncFields(e *models.Endpoint) error {
	for id, f := range r.fields {
		if f.Endpoint() == e {
			delete(r.fields, id)
		}
	}

	for _, list := range []func() ([]*models.Field, error){e.Request, e.Response} {
		fields, err := list()
		if err != nil {
			return err
		}
		for _, f := range fields {
			r.CreateField(f)
		}
	}

	return nil
}

// EndpointDrafts — черновики endpoint контроллера в порядке создания.
func (r *Repository) EndpointDrafts(controllerId uuid.UUID) []*Draft[models.EndpointValues] {
	return r.endpointDrafts.children(controllerId)
}

// attributeName проверяет, что имя колонки свободно; пустое заменяет именем по умолчанию.
// У FK-колонки с таблицей пустое имя — <таблица>_<PK таблицы> (ResolveFk уже вывел FkColumn),
// если оно свободно (FAQ 43).
func (r *Repository) attributeName(entity *models.Entity, id uuid.UUID, v *models.AttributeValues) error {
	if v.NameDb == "" && v.Type.Name == typeconv.ColumnFk && v.FkTable != "" && v.FkColumn != "" {
		if fkName := v.FkTable + "_" + v.FkColumn; r.checkAttributeNameFree(entity, id, fkName) == nil {
			v.NameDb = fkName
			return nil
		}
	}
	name, err := models.OrDefaultName(v.NameDb, models.DefaultAttributeName, func(name string) error {
		return r.checkAttributeNameFree(entity, id, name)
	})
	v.NameDb = name

	return err
}

// checkAttributeNameFree — имя колонки не занято колонкой или другим черновиком таблицы.
func (r *Repository) checkAttributeNameFree(entity *models.Entity, id uuid.UUID, nameDb string) error {
	if err := entity.CheckAttributeNameFree(nameDb, id); err != nil {
		return err
	}
	for _, d := range r.attrDrafts.children(entity.Id()) {
		if d.Id != id && d.Values.NameDb == nameDb {
			return models.AttributeNameTaken(nameDb, entity.Name())
		}
	}

	return nil
}
