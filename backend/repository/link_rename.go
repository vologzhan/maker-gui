package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// confirmLinked — ошибка черновика, который записался бы сам, но у правки есть список (Р1, №29).
const confirmLinked = "Linked records need confirmation: restore the old name, then enter the new one again."

// confirmedLinks — выбор в окне для записи узла id на время одного put: писатель применяет его,
// только если список той же версии.
type confirmedLinks struct {
	id      uuid.UUID
	version string
	choices []models.LinkChoice
}

// UpdateEntity — PUT таблицы id (TASK п. 2, №20): переименование со списком связанных сущностей.
// Не nil-список — ничего не записано и черновик не менялся: нужен (новый) выбор. Ошибки значений
// самой таблицы — черновик без списка (UX §4 п. 3).
func (r *Repositories) UpdateEntity(id uuid.UUID, v models.EntityValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	serviceId, err := r.tableService(id)
	if err != nil {
		return nil, nil, err
	}
	v = r.entityValues(id, v)
	g, list, err := r.renameList(serviceId, id, v)
	if err != nil {
		return nil, nil, err
	}
	if list.Version() == "" {
		errs, err := r.PutEntity(serviceId, id, v, PutUpdate)
		return errs, nil, err
	}
	ops, ok := models.Resolve(list, req.Choices)
	if req.Version != list.Version() || !ok {
		return nil, &list, nil
	}
	if _, written := r.entities[id]; !written {
		r.renameDrafts(g, ops)
		errs, err := r.PutEntity(serviceId, id, v, PutUpdate)
		return errs, nil, err
	}

	c := confirmedLinks{id, list.Version(), req.Choices}
	return nil, nil, confirmedPut(r, &r.entityDrafts, c, func() (models.FieldErrors, error) {
		return r.PutEntity(serviceId, id, v, PutUpdate)
	})
}

// renameList — список переименования таблицы id в v.Name; пуст, если у значений есть ошибки
// или прежнего имени нет.
func (r *Repositories) renameList(serviceId, id uuid.UUID, v models.EntityValues) (models.LinkGraph, models.LinkList, error) {
	errs, err := r.EntityErrors(serviceId, id, v)
	if err != nil || len(errs.WithoutWaiting()) > 0 {
		return models.LinkGraph{}, models.LinkList{}, err
	}
	g, err := r.linkGraph(serviceId)
	if err != nil {
		return models.LinkGraph{}, models.LinkList{}, err
	}
	if root, ok := graphTable(g, []uuid.UUID{id}); !ok || root.Name == "" {
		return g, models.LinkList{}, nil
	}

	return g, models.RenameTableLinks(g, id, v.Name), nil
}

// confirmedPut — put записанного узла c.id с выбором c; не записался — ошибки как у PutStrict,
// черновик узла — как до запроса.
func confirmedPut[V models.DraftValues](r *Repositories, store *drafts[V], c confirmedLinks, put func() (models.FieldErrors, error)) error {
	var saved *Draft[V]
	if d := store.find(c.id); d != nil {
		copied := *d
		saved = &copied
	}
	r.confirmed = &c
	errs, err := put()
	r.confirmed = nil
	if err != nil || len(errs) == 0 {
		return err
	}
	store.remove(c.id)
	if saved != nil {
		store.items = append(store.items, saved)
	}

	return errs
}

// confirmedOps — действия по выбору из put для списка list узла id (Р1): списка нет — пусто;
// выбора той же версии нет — false.
func (r *Repositories) confirmedOps(id uuid.UUID, list models.LinkList) ([]models.LinkOp, bool) {
	if list.Version() == "" {
		return nil, true
	}
	c := r.confirmed
	if c == nil || c.id != id || c.version != list.Version() {
		return nil, false
	}

	return models.Resolve(list, c.choices)
}

// confirmText — текст ошибки черновика, который ждёт выбора по списку list: own — если правка меняет
// только свой сервис.
func confirmText(g models.LinkGraph, list models.LinkList, own string) string {
	if list.ChangesOthers(g.Service) {
		return confirmClients
	}

	return own
}

// confirmedRename — действия переименования записанной таблицы e в name по выбору из put (Р1):
// списка нет — пусто; выбора для этого списка нет — ошибка поля name.
func (r *Repositories) confirmedRename(e *models.Entity, name string) (models.LinkGraph, []models.LinkOp, error) {
	g, err := r.linkGraph(e.Service().Id())
	if err != nil {
		return models.LinkGraph{}, nil, err
	}
	list := models.RenameTableLinks(g, e.Id(), name)
	ops, ok := r.confirmedOps(e.Id(), list)
	if !ok {
		return g, nil, models.ConfirmErr("name", confirmText(g, list, confirmLinked))
	}

	return g, ops, nil
}

// renameWritten переименовывает записанные колонки и связки по ops: сначала колонки, затем
// таблицы (fk_table колонок следует за целями в SyncFks).
func (r *Repositories) renameWritten(ops []models.LinkOp) error {
	for _, op := range ops {
		if a, ok := r.attributes[op.Id]; ok && op.Kind == models.OpRenameColumn {
			v := a.Values()
			v.NameDb = op.Name
			if err := a.Update(v); err != nil {
				return err
			}
		}
	}
	for _, op := range ops {
		if e, ok := r.entities[op.Id]; ok && op.Kind == models.OpRenameTable {
			if err := e.Update(op.Name); err != nil {
				return err
			}
		}
	}

	return nil
}

// renameDrafts — автоимена в черновиках по ops; черновик таблицы меняется, если его имя то же, что в
// снимке g (автоматическое). Записанное не трогается.
func (r *Repositories) renameDrafts(g models.LinkGraph, ops []models.LinkOp) {
	for _, op := range ops {
		switch op.Kind {
		case models.OpRenameDraft:
			if d := r.attrDrafts.find(op.Id); d != nil {
				d.Values.NameDb = op.Name
			}
		case models.OpRenameTable:
			if d := r.entityDrafts.find(op.Id); d != nil {
				if t, _ := graphTable(g, []uuid.UUID{op.Id}); d.Values.Name == t.Name {
					d.Values.Name = op.Name
				}
			}
		}
	}
}

// renamedTables — прежнее → новое имя записанных таблиц: корня id и связок из ops.
func (r *Repositories) renamedTables(g models.LinkGraph, id uuid.UUID, name string, ops []models.LinkOp) map[string]string {
	out := map[string]string{}
	if root, ok := graphTable(g, []uuid.UUID{id}); ok && root.Name != name {
		out[root.Name] = name
	}
	for _, op := range ops {
		if _, written := r.entities[op.Id]; written && op.Kind == models.OpRenameTable {
			t, _ := graphTable(g, []uuid.UUID{op.Id})
			out[t.Name] = op.Name
		}
	}

	return out
}

// followNames переводит ссылки черновиков таблиц снимка g по имени (fk_table, ek_table других сервисов,
// цели связки-черновика) на новые имена names — и при Keep, и у ручных имён (№18).
func (r *Repositories) followNames(g models.LinkGraph, serviceId uuid.UUID, names map[string]string) {
	if len(names) == 0 {
		return
	}
	for _, d := range r.attrDrafts.items {
		table, ok := graphTable(g, []uuid.UUID{d.ParentId})
		if !ok {
			continue
		}
		name, ok := names[g.Ref(table, d.Values)]
		switch {
		case !ok:
		case table.External:
			d.Values.Ek.Table = name
		default:
			d.Values.FkTable = name
		}
	}
	for _, d := range r.entityDrafts.children(serviceId) {
		targets := make([]string, len(d.Values.LinkTables))
		for i, target := range d.Values.LinkTables {
			targets[i] = target
			if name, ok := names[target]; ok {
				targets[i] = name
			}
		}
		if len(targets) > 0 {
			d.Values.LinkTables = targets
		}
	}
}
