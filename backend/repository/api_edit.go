package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// confirmClients — ошибка черновика, чья запись изменит клиентов других сервисов, а выбора в окне не было.
const confirmClients = "Other services will change: review the changes to save."

// apiEdit — правка узла API id области area: по ней строится список окна — и до записи, и в писателе.
type apiEdit struct {
	area, id uuid.UUID
	name     string
	// links — узлы своего раздела, которые следуют за именем; nil — таких нет
	links func(g models.ApiGraph, root uuid.UUID, name string) models.LinkList
	// asks — запись узла сама спросит выбор из put; иначе узел не записан, и до его записи меняются только
	// связанные с ним
	asks bool
	// source — что запись меняет в API сервиса; nil — клиентов она не касается
	source models.SourceEdit
	// field — поле, под которым показать ошибку «нужен выбор»: то, из-за которого черновик ждал записи
	field string
}

func (r *Repositories) controllerEdit(id uuid.UUID, v models.ControllerValues) apiEdit {
	edit := apiEdit{area: r.parentOf(id), id: id, name: v.Name, links: models.RenameControllerLinks, field: "name"}
	if c, ok := r.controllers[id]; ok {
		edit.asks, edit.source = true, c.SourceEdit(v.Name, v.Path)
	}

	return edit
}

// endpointEdit — правка endpoint id владельца ownerId; типы, которых maker не разобрал, — пусты.
func (r *Repositories) endpointEdit(ownerId, id uuid.UUID, v models.EndpointValues) (apiEdit, error) {
	edit := apiEdit{area: r.areaOf(ownerId), id: id, name: v.Name, links: models.RenameEndpointLinks}
	e, ok := r.endpoints[id]
	if !ok {
		return edit, nil
	}
	old, err := e.Values()
	if _, err := fieldErrors(err); err != nil {
		return edit, err
	}
	edit.asks, edit.source = true, e.SourceEdit(v)
	edit.field = changedField(
		change{"name", v.Name != old.Name}, change{"method", v.Method != old.Method},
		change{"path", v.Path != old.Path}, change{"request_id", v.Request != old.Request}, change{"response_id", true},
	)

	return edit, nil
}

func (r *Repositories) fileEdit(id uuid.UUID, v models.DtoFileValues) apiEdit {
	areaId, _, _ := r.filePlace(id)
	_, written := r.files[id]

	return apiEdit{area: areaId, id: id, name: v.Name, links: models.RenameFileLinks, asks: written, field: "name"}
}

func (r *Repositories) dtoEdit(fileId, id uuid.UUID, v models.DtoValues) apiEdit {
	areaId, _, _ := r.filePlace(fileId)
	edit := apiEdit{area: areaId, id: id, name: v.Name, links: models.RenameDtoLinks, field: "name"}
	if _, ok := r.dtos[id]; ok {
		edit.asks, edit.source = true, models.RenameSourceDto(id, v.Name)
	}

	return edit
}

// fieldEdit — правка поля id. Новое поле записанного Dto тоже меняет клиентов, если оно — часть пути (№45).
func (r *Repositories) fieldEdit(dtoId, id uuid.UUID, v models.FieldValues) apiEdit {
	areaId, _, _ := r.filePlace(r.dtoFile(dtoId))
	edit := apiEdit{area: areaId, id: id, name: v.Name, field: "sources"}
	if _, ok := r.dtos[dtoId]; ok {
		edit.asks, edit.source = true, models.PutSourceField(dtoId, id, v)
	}
	if f, ok := r.fields[id]; ok {
		old, _ := f.Values() // неизвестный тип пуст: он отличается от любого
		edit.field = changedField(
			change{"name", v.Name != old.Name},
			change{"dto_id", v.Type.Name == typeconv.Object && v.Type.Dto != old.Type.Dto}, change{"type", true},
		)
	}

	return edit
}

type change struct {
	field   string
	changed bool
}

// changedField — первое изменённое поле.
func changedField(changes ...change) string {
	for _, c := range changes {
		if c.changed {
			return c.field
		}
	}

	return ""
}

// editLinks — список окна для правки: связанные узлы своего раздела и клиенты других сервисов.
func (r *Repositories) editLinks(edit apiEdit) (models.LinkList, error) {
	var g models.ApiGraph
	list := models.LinkList{Root: edit.id}
	if edit.links != nil {
		var err error
		if g, err = r.apiGraph(edit.area, edit.id); err != nil {
			return list, err
		}
		list = edit.links(g, edit.id, edit.name)
	}

	return r.withClients(edit.area, g, list, edit.source)
}

// updateWritten — put записанного узла id со списком links. Значения с ошибками сохраняются в черновик без
// списка: узел не пишется.
func updateWritten[V models.DraftValues](r *Repositories, k draftKind[V], id, parentId uuid.UUID, v V, req LinkRequest, links func() (models.LinkList, error), put func() (models.FieldErrors, error)) (models.FieldErrors, *models.LinkList, error) {
	errs, err := k.errorsOf(parentId, id, v)
	if err != nil {
		return nil, nil, err
	}
	var list models.LinkList
	if len(errs) == 0 {
		if list, err = links(); err != nil {
			return nil, nil, err
		}
	}
	if list.Version() == "" {
		errs, err := put()
		return errs, nil, err
	}
	if _, ok := req.accept(list); !ok {
		return nil, &list, nil
	}

	return nil, nil, confirmedPut(r, k.store, confirmedLinks{id, list.Version(), req.Choices}, put)
}

// updateLinked — put правки edit со списком: черновику он нужен, как только годится имя.
func updateLinked[V models.DraftValues](r *Repositories, k draftKind[V], edit apiEdit, parentId uuid.UUID, v V, req LinkRequest, put func() (models.FieldErrors, error)) (models.FieldErrors, *models.LinkList, error) {
	links := func() (models.LinkList, error) { return r.editLinks(edit) }
	if edit.asks {
		return updateWritten(r, k, edit.id, parentId, v, req, links, put)
	}
	errs, err := k.errorsOf(parentId, edit.id, v)
	if err != nil {
		return nil, nil, err
	}
	var list models.LinkList
	if !hasError(errs, "name") {
		if list, err = links(); err != nil {
			return nil, nil, err
		}
	}
	if list.Version() != "" {
		ops, ok := req.accept(list)
		if !ok {
			return nil, &list, nil
		}
		if err := r.renameLinkedOfDraft(edit.area, ops); err != nil {
			return nil, nil, err
		}
	}
	errs, err = put()

	return errs, nil, err
}

// writeEdit записывает узел правки edit функцией update вместе со связанными и клиентами по выбору из
// put. У правки есть список, а выбора нет — ошибка поля, ничего не изменено (Р1).
func (r *Repositories) writeEdit(edit apiEdit, update func() error) error {
	list, err := r.editLinks(edit)
	if err != nil {
		return err
	}
	ops, ok := r.confirmedOps(edit.id, list)
	if !ok {
		if list.HasClients() {
			return models.ConfirmErr(edit.field, confirmClients)
		}
		return models.ConfirmErr("name", confirmLinked)
	}

	return r.writeRenamed(r.area(edit.area).Service(), ops, update)
}

// writeRenamed — одна запись update и переименований ops; черновики меняются после неё.
func (r *Repositories) writeRenamed(s *models.Service, ops []models.LinkOp, update func() error) error {
	var after func()
	err := r.changeApi(s, ops, func() error {
		err := update()
		if err == nil {
			after, err = r.renameLinked(ops)
		}
		return err
	})
	if err == nil {
		after()
	}

	return err
}

// renameLinkedOfDraft — связанные переименования незаписанного узла: записанные — одной записью, затем черновики.
func (r *Repositories) renameLinkedOfDraft(areaId uuid.UUID, ops []models.LinkOp) error {
	area := r.area(areaId)
	if area == nil {
		after, err := r.renameLinked(ops)
		if err == nil {
			after()
		}
		return err
	}

	return r.writeDraft(func() error {
		return r.writeRenamed(area.Service(), ops, func() error { return nil })
	})
}
