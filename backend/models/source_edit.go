package models

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// SourceEdit — правка снимка API источника: то же, что сделает с ним запись узла. По ней список окна
// показывает изменения клиентов до записи. Узла, которого в снимке нет, правка не касается.
type SourceEdit func(*SourceApi)

// with — снимок после правки edit; nil — правка источник не меняет.
func (a SourceApi) with(edit SourceEdit) SourceApi {
	if edit == nil {
		return a
	}
	out := SourceApi{
		Controllers: slices.Clone(a.Controllers), Endpoints: slices.Clone(a.Endpoints), Dtos: slices.Clone(a.Dtos),
	}
	for i := range out.Dtos {
		out.Dtos[i].Fields = slices.Clone(out.Dtos[i].Fields)
	}
	edit(&out)

	return out
}

// SourceEdit — правка контроллера: Update с теми же значениями.
func (c *Controller) SourceEdit(name, path string) SourceEdit {
	from, to := c.Path(), c.pathAfter(name, path)

	return func(a *SourceApi) {
		renameSourceController(c.Id(), name)(a)
		for i := range a.Endpoints {
			if e := &a.Endpoints[i]; e.Controller == c.Id() {
				e.Path = to + strings.TrimPrefix(e.Path, from)
			}
		}
	}
}

func renameSourceController(id uuid.UUID, name string) SourceEdit {
	return func(a *SourceApi) {
		if c := findId(a.Controllers, id, func(c SourceController) uuid.UUID { return c.Id }); c != nil {
			c.Name = name
		}
	}
}

// SourceEdit — правка endpoint: Update с теми же значениями. Метод клиента источником не бывает.
func (e *Endpoint) SourceEdit(v EndpointValues) SourceEdit {
	if e.client != nil {
		return nil
	}
	path := e.controller.Path() + e.pathAfter(v)

	return func(a *SourceApi) {
		if now := findId(a.Endpoints, e.Id(), sourceEndpointId); now != nil {
			now.Name, now.Method, now.Path, now.Request, now.Response = v.Name, v.Method, path, v.Request, v.Response
		}
	}
}

// RenameSourceDto — новое имя Dto id.
func RenameSourceDto(id uuid.UUID, name string) SourceEdit {
	return func(a *SourceApi) {
		if d := findId(a.Dtos, id, sourceDtoId); d != nil {
			d.Name = name
		}
	}
}

// AddSourceDto — новый Dto раздела без полей, затем правка next, которая на него ссылается.
func AddSourceDto(id uuid.UUID, section Section, name string, next SourceEdit) SourceEdit {
	return func(a *SourceApi) {
		a.Dtos = append(a.Dtos, SourceDto{Id: id, Section: section, Name: name})
		if next != nil {
			next(a)
		}
	}
}

// PutSourceField — новое поле id Dto dtoId или новые значения v прежнего.
func PutSourceField(dtoId, id uuid.UUID, v FieldValues) SourceEdit {
	return func(a *SourceApi) {
		d := findId(a.Dtos, dtoId, sourceDtoId)
		if d == nil {
			return
		}
		f := writtenField(id, v)
		if now := findId(d.Fields, id, sourceFieldId); now != nil {
			*now = f
			return
		}
		d.Fields = append(d.Fields, f)
	}
}

// writtenField — снимок поля id, каким он будет после записи значений v.
func writtenField(id uuid.UUID, v FieldValues) SourceField {
	values := map[string]string{}
	if err := setTagValues(values, v, v.Name); err != nil {
		// источники проверены до записи: сама запись вернёт ту же ошибку
		return SourceField{Id: id, Name: v.Name, Type: v.Type}
	}
	if v.Type.Name != typeconv.Object {
		v.Type.Dto = uuid.Nil
	}
	v.Sources, v.Header = nil, ""
	if v.Section == SectionRequest {
		v.Sources, v.Header = typeconv.ParseFieldTags(values[fieldTags])
	}

	return newSourceField(id, v, values[fieldTags], v.Name)
}

// DeleteFromSource — удаление узлов ids: вместе с контроллером — его endpoint; у endpoint удалённых Dto
// раздел пуст, поля на них становятся string, как у Field.Unlink.
func DeleteFromSource(ids ...uuid.UUID) SourceEdit {
	gone := idSet{}
	for _, id := range ids {
		gone[id] = true
	}

	return func(a *SourceApi) {
		a.Endpoints = slices.DeleteFunc(a.Endpoints, func(e SourceEndpoint) bool { return gone[e.Id] || gone[e.Controller] })
		a.Dtos = slices.DeleteFunc(a.Dtos, func(d SourceDto) bool { return gone[d.Id] })
		for i := range a.Endpoints {
			for _, ref := range []*uuid.UUID{&a.Endpoints[i].Request, &a.Endpoints[i].Response} {
				if gone[*ref] {
					*ref = uuid.Nil
				}
			}
		}
		for i := range a.Dtos {
			d := &a.Dtos[i]
			d.Fields = slices.DeleteFunc(d.Fields, func(f SourceField) bool { return gone[f.Id] })
			for j := range d.Fields {
				if t := &d.Fields[j].Type; gone[t.Dto] {
					t.Name, t.Dto = "string", uuid.Nil
				}
			}
		}
	}
}
