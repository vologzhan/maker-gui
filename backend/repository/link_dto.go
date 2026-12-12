package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// dtoField — поле, ссылающееся на удаляемый DTO-тип: записанное (nil — только черновик), черновик
// (nil — нет) и какая из версий ссылается на тип. Delete удаляет обе, Unlink меняет только ссылающиеся.
type dtoField struct {
	written    *models.Field
	writtenRef bool
	draft      *Draft[models.FieldValues]
	draftRef   bool
	ref        models.DtoFieldRef
}

// dtoDelete — удаление DTO-типа id со списком полей: записанный тип dto (nil — черновик), поля по id.
type dtoDelete struct {
	controllerId uuid.UUID
	id           uuid.UUID
	dto          *models.Dto
	fields       map[uuid.UUID]dtoField
	ops          []models.LinkOp
}

// DeleteDtoType удаляет DTO-тип id — записанный или черновик — с полями по выбору req (TASK п. 4,
// №7, №20). Не nil-список — ничего не записано: нужен (новый) выбор.
func (r *Repository) DeleteDtoType(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	controllerId, name, dto, err := r.dtoOf(id)
	if err != nil {
		return nil, err
	}
	fields, err := r.dtoFields(controllerId, id, name, dto != nil)
	if err != nil {
		return nil, err
	}
	refs := make([]models.DtoFieldRef, 0, len(fields))
	byId := map[uuid.UUID]dtoField{}
	for _, f := range fields {
		refs = append(refs, f.ref)
		byId[f.ref.Id] = f
	}
	list := models.DeleteDtoLinks(id, refs)
	if req.Preview || req.Version != list.Version() {
		return &list, nil
	}
	ops, ok := models.Resolve(list, req.Choices)
	if !ok {
		return &list, nil
	}

	return nil, r.applyDtoDelete(dtoDelete{controllerId, id, dto, byId, ops})
}

// dtoOf — DTO-тип id: контроллер, имя (snake), записанный узел (nil — черновик); нет ни того, ни
// другого — 404.
func (r *Repository) dtoOf(id uuid.UUID) (uuid.UUID, string, *models.Dto, error) {
	if d, ok := r.dtos[id]; ok {
		return d.Controller().Id(), d.Name(), d, nil
	}
	if d := r.dtoDrafts.find(id); d != nil {
		return d.ParentId, strcase.ToSnake(d.Values.Name), nil, nil
	}

	return uuid.Nil, "", nil, notFound("repository: dto '%s' not found", id)
}

// dtoFields — поля контроллера controllerId, ссылающиеся на DTO-тип id с именем name: записанные
// и черновики. Поля самого типа не входят. Строка есть, если ссылается записанная часть или черновик.
// По имени ссылаются только на записанный тип (written): у незаписанного имя может быть пустым или
// занятым другим типом, ссылка на него — только id.
func (r *Repository) dtoFields(controllerId, id uuid.UUID, name string, written bool) ([]dtoField, error) {
	byId := map[uuid.UUID]*dtoField{}
	var order []uuid.UUID
	add := func(fid uuid.UUID) *dtoField {
		if f, ok := byId[fid]; ok {
			return f
		}
		byId[fid] = &dtoField{written: r.fields[fid]}
		order = append(order, fid)

		return byId[fid]
	}
	if c, ok := r.controllers[controllerId]; ok && written {
		refs, err := c.TypeFields(name)
		if err != nil {
			return nil, err
		}
		for _, f := range refs {
			if f.ParentId() != id {
				add(f.Id()).writtenRef = true
			}
		}
	}
	for _, d := range r.fieldDrafts.items {
		if d.ParentId == id || r.parentOf(d.ParentId) != controllerId {
			continue
		}
		f := add(d.Id)
		f.draft = d
		f.draftRef = written && d.Values.Type.Name == name || d.Values.Type.Name == id.String()
	}

	var out []dtoField
	for _, fid := range order {
		f := byId[fid]
		if !f.writtenRef && !f.draftRef {
			continue
		}
		f.ref = r.dtoFieldRef(fid, f)
		out = append(out, *f)
	}

	return out, nil
}

// dtoFieldRef — строка списка поля fid: «endpoint / part / поле» или «DTO (dto) / поле»; path —
// path-поле request (Р5).
func (r *Repository) dtoFieldRef(fid uuid.UUID, f *dtoField) models.DtoFieldRef {
	var part models.Part
	var name, source string
	var parent uuid.UUID
	if f.draft != nil {
		part, name, source, parent = f.draft.Values.Part, f.draft.Values.Name, f.draft.Values.Source, f.draft.ParentId
	} else {
		part, name, source, parent = f.written.Part(), f.written.Name(), f.written.Source(), f.written.ParentId()
	}
	// path-поле задаёт запись в файле: в черновике источник мог измениться
	if f.written != nil {
		source = f.written.Source()
	}
	text := r.partName(parent) + " / " + string(part) + " / " + name
	if part == models.PartDto {
		text = r.partName(parent) + " (dto) / " + name
	}

	return models.DtoFieldRef{
		Id: fid, Text: text, Draft: f.draft != nil,
		Path: part == models.PartRequest && source == typeconv.SourcePath,
	}
}

// partName — имя endpoint или DTO-типа id, записанного или черновика; пусто — нет такого.
func (r *Repository) partName(id uuid.UUID) string {
	if e, ok := r.endpoints[id]; ok {
		return e.Name()
	}
	if d, ok := r.dtos[id]; ok {
		return d.Name()
	}
	if d := r.endpointDrafts.find(id); d != nil {
		return d.Values.Name
	}
	if d := r.dtoDrafts.find(id); d != nil {
		return d.Values.Name
	}

	return ""
}

// applyDtoDelete — удаление DTO-типа по выбору одной правкой: записанные поля разрываются или
// удаляются, затем тип; один Flush. Черновики меняются после записи (№18, №20).
func (r *Repository) applyDtoDelete(p dtoDelete) error {
	written := p.dto != nil
	for _, op := range p.ops {
		f := p.fields[op.Id]
		written = written || f.writtenRef || f.written != nil && op.Kind == models.OpDeleteField
	}
	unlinked := map[uuid.UUID]models.FieldValues{}
	if written {
		s := r.controllers[p.controllerId].Service()
		err := r.writeDraft(func() error {
			for _, op := range p.ops {
				f := p.fields[op.Id]
				switch {
				case f.written == nil:
				case op.Kind == models.OpDeleteField:
					if err := f.written.Delete(); err != nil {
						return err
					}
					r.DeleteField(f.written)
				case f.writtenRef:
					v, err := f.written.Unlink()
					if err != nil {
						return err
					}
					unlinked[op.Id] = v
				}
			}
			if p.dto != nil {
				if err := p.dto.Delete(); err != nil {
					return err
				}
				r.DeleteDto(p.dto)
			}

			return s.Flush()
		})
		if err != nil {
			return err
		}
	}
	r.afterDtoDelete(p, unlinked)
	_, err := r.settle()

	return err
}

// afterDtoDelete — черновики после записи: поля с ссылкой на тип получают пустой тип, удалённые
// поля — без черновиков, записанные разорванные без черновика получают его.
func (r *Repository) afterDtoDelete(p dtoDelete, unlinked map[uuid.UUID]models.FieldValues) {
	for _, op := range p.ops {
		f := p.fields[op.Id]
		if op.Kind == models.OpDeleteField {
			r.DeleteDraft(op.Id)
			continue
		}
		if f.draft != nil && f.draftRef {
			f.draft.Values.Type.Name = ""
			f.draft.WriteErrors = nil
		}
		if v, ok := unlinked[op.Id]; ok && f.draft == nil {
			r.fieldDrafts.save(op.Id, f.written.ParentId(), v)
		}
	}
	r.DeleteDraft(p.id)
}
