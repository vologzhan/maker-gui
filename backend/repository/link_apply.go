package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// LinkRequest — выбор пользователя в окне связанных сущностей (№8, №20): Preview — только
// показать список; Version — версия списка, по которой сделан выбор Choices.
type LinkRequest struct {
	Preview bool
	Version string
	Choices []models.LinkChoice
}

// DeleteTable удаляет таблицу id — записанную или черновик — со связанными сущностями по выбору
// req (TASK п. 4, №1, №2, №18, №20). Не nil-список — ничего не записано: нужен (новый) выбор.
func (r *Repository) DeleteTable(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	serviceId, err := r.tableService(id)
	if err != nil {
		return nil, err
	}
	g, err := r.linkGraph(serviceId)
	if err != nil {
		return nil, err
	}
	list := models.DeleteTableLinks(g, id)
	if req.Preview || req.Version != list.Version() {
		return &list, nil
	}
	ops, ok := models.Resolve(list, req.Choices)
	if !ok {
		return &list, nil
	}
	plan, err := r.deletePlan(serviceId, id, g, ops)
	if err != nil {
		return nil, err
	}

	return nil, r.applyDelete(serviceId, plan)
}

// tableService — сервис записанной таблицы или черновика таблицы id; нет ни того, ни другого — 404.
func (r *Repository) tableService(id uuid.UUID) (uuid.UUID, error) {
	if e, ok := r.entities[id]; ok {
		return e.Service().Id(), nil
	}
	if d := r.entityDrafts.find(id); d != nil {
		return d.ParentId, nil
	}

	return uuid.Nil, notFound("repository: entity '%s' not found", id)
}

// deleteOps — действия удаления, разобранные на записанное и черновики. gone — удаляемые
// таблицы (id записанных и черновиков), refs — id таблиц по значению fk_table до правки,
// graph — снимок до правки.
type deleteOps struct {
	gone     map[uuid.UUID]bool
	refs     map[string]uuid.UUID
	graph    models.LinkGraph
	tables   []*models.Entity
	unlinked []*models.Attribute
	deleted  []*models.Attribute
	// plain — связки, которые после Unlink становятся обычными таблицами; plainIds — вместе с черновиками
	plain    []*models.Entity
	plainIds []uuid.UUID
	// draftUnlink — черновики колонок, которые теряют цель, если она удаляется
	draftUnlink []uuid.UUID
	draftDelete []uuid.UUID
	// draftLinks — связки-черновики с целями: id таблицы → номера разрываемых целей (Р4)
	draftLinks map[uuid.UUID][]int
}

func (p *deleteOps) written() bool {
	return len(p.tables)+len(p.unlinked)+len(p.deleted)+len(p.plain) > 0
}

// deletePlan — действия ops; ссылки на root разрываются, сама root удаляется; проверка до первой мутации.
func (r *Repository) deletePlan(serviceId, root uuid.UUID, g models.LinkGraph, ops []models.LinkOp) (*deleteOps, error) {
	p := &deleteOps{
		gone: map[uuid.UUID]bool{root: true}, refs: map[string]uuid.UUID{}, graph: g,
		draftLinks: map[uuid.UUID][]int{},
	}
	if s, ok := r.services[serviceId]; ok {
		entities, err := s.Entities()
		if err != nil {
			return nil, err
		}
		for _, e := range entities {
			p.refs[e.NameDb()] = e.Id()
		}
	}
	for _, op := range ops {
		switch op.Kind {
		case models.OpDeleteTable:
			p.gone[op.Id] = true
			p.addTable(r, op.Id)
		case models.OpUnlinkTable:
			p.plainIds = append(p.plainIds, op.Id)
			if e, ok := r.entities[op.Id]; ok {
				p.plain = append(p.plain, e)
			}
		}
	}
	for _, op := range ops {
		if err := p.addColumn(r, op); err != nil {
			return nil, err
		}
	}
	p.addTable(r, root)

	return p, nil
}

// addTable — таблица id к удалению; её черновики (и черновики колонок) удаляются после записи.
func (p *deleteOps) addTable(r *Repository, id uuid.UUID) {
	if e, ok := r.entities[id]; ok {
		p.tables = append(p.tables, e)
	}
	p.draftDelete = append(p.draftDelete, id)
}

// addColumn — действие над колонкой: у записанной Unlink разрывает ссылку на диске, только если
// её цель удаляется; черновик поверх неё теряет цель по тому же правилу (№18). Колонки связки-
// черновика с целями ещё нет: Unlink разрывает её цель (Р4).
func (p *deleteOps) addColumn(r *Repository, op models.LinkOp) error {
	if op.Kind == models.OpDeleteTable || op.Kind == models.OpUnlinkTable {
		return nil
	}
	a, written := r.attributes[op.Id]
	switch {
	case !written && r.attrDrafts.find(op.Id) == nil:
		d, slot, ok := r.draftLinkSlot(op.Id)
		if !ok {
			return notFound("repository: column '%s' not found", op.Id)
		}
		p.draftLinks[d.Id] = append(p.draftLinks[d.Id], slot)
	case op.Kind == models.OpDeleteColumn:
		if written {
			p.deleted = append(p.deleted, a)
		}
		p.draftDelete = append(p.draftDelete, op.Id)
	default:
		if written && p.goneRef(a.FkTable()) {
			p.unlinked = append(p.unlinked, a)
		}
		p.draftUnlink = append(p.draftUnlink, op.Id)
	}

	return nil
}

// goneRef — значение fk_table ведёт на удаляемую таблицу.
func (p *deleteOps) goneRef(ref string) bool {
	ids := targetId(ref, p.refs)

	return len(ids) > 0 && p.gone[ids[0]]
}

// unlinkedType — тип колонки после разрыва ссылки ref: int или uuid по PK удаляемой таблицы.
func (p *deleteOps) unlinkedType(ref string) typeconv.ColumnType {
	if t, ok := graphTable(p.graph, targetId(ref, p.refs)); ok && t.PkType == "uuid" {
		return typeconv.ColumnType{Name: "uuid"}
	}

	return typeconv.ColumnType{Name: "int"}
}

// applyDelete — записанное одной правкой таблиц (один Flush, одна миграция): пары связок
// фиксируются, колонки разрываются, удаляются, затем связки и сама таблица. После записи меняются
// черновики (№18, №20), затем обычный settle.
func (r *Repository) applyDelete(serviceId uuid.UUID, p *deleteOps) error {
	if p.written() {
		s := r.services[serviceId]
		err := r.writeDraft(func() error {
			return r.ChangeTables(s, func() error { return r.deleteWritten(s, p) })
		})
		if err != nil {
			return err
		}
	}
	r.afterDelete(p)
	_, err := r.settle()

	return err
}

// afterDelete — черновики после записи (№18): ссылки на удаляемую таблицу становятся int/uuid по её PK,
// связки после Unlink — обычными таблицами, связки-черновики разбиваются (Р4), удалённое — без черновиков.
func (r *Repository) afterDelete(p *deleteOps) {
	for _, id := range p.draftUnlink {
		if d := r.attrDrafts.find(id); d != nil && d.Values.Type.Name == typeconv.ColumnFk && p.goneRef(d.Values.FkTable) {
			d.Values.Type = p.unlinkedType(d.Values.FkTable)
			d.Values.FkTable, d.Values.FkColumn, d.Values.FkType = "", "", ""
		}
	}
	for id, slots := range p.draftLinks {
		r.splitDraftLink(r.entityDrafts.find(id), slots, p)
	}
	for _, id := range p.plainIds {
		r.plainDrafts(id)
	}
	for _, id := range p.draftDelete {
		r.DeleteDraft(id)
	}
}

func (r *Repository) deleteWritten(s *models.Service, p *deleteOps) error {
	if err := fixPairs(s); err != nil {
		return err
	}
	for _, e := range p.plain {
		if _, err := e.SetLinks(false, nil); err != nil {
			return err
		}
	}
	for _, a := range p.unlinked {
		if err := a.Unlink(); err != nil {
			return err
		}
	}
	for _, a := range p.deleted {
		if err := a.Delete(); err != nil {
			return err
		}
		r.DeleteAttribute(a)
	}
	for _, t := range p.tables {
		if err := t.Delete(); err != nil {
			return err
		}
		r.DeleteEntity(t)
	}

	return nil
}

// fixPairs фиксирует связующие пары связок сервиса: разрыв колонок не должен их сменить.
func fixPairs(s *models.Service) error {
	entities, err := s.Entities()
	if err != nil {
		return err
	}
	for _, e := range entities {
		if err := e.FixPair(); err != nil {
			return err
		}
	}

	return nil
}

// plainDrafts — черновики таблицы id и её колонок без признаков связки m2m.
func (r *Repository) plainDrafts(id uuid.UUID) {
	if d := r.entityDrafts.find(id); d != nil {
		d.Values.M2m, d.Values.LinkColumns = false, nil
		d.WriteErrors = nil
	}
	for _, d := range r.attrDrafts.children(id) {
		d.Values.Link = false
		d.WriteErrors = nil
	}
}

// splitDraftLink — Unlink связки-черновика d (Р4, №32): вместо целей — две колонки-черновика: у
// разорванных целей slots — int/uuid по PK цели, у оставшейся — FK. Имена — автоимена целей по
// снимку до правки, у безымянной цели имя пустое.
func (r *Repository) splitDraftLink(d *Draft[models.EntityValues], slots []int, p *deleteOps) {
	taken := draftNames(r.attrDrafts.children(d.Id), columnName)
	for i, ref := range d.Values.LinkTables {
		v := models.AttributeValues{Type: typeconv.ColumnType{Name: typeconv.ColumnFk}, FkTable: ref}
		if slices.Contains(slots, i) {
			v.Type, v.FkTable = p.unlinkedType(ref), ""
		}
		if t, ok := graphTable(p.graph, targetId(ref, p.refs)); ok && t.Name != "" {
			v.NameDb = models.FkName(t.Name, t.PkName, taken)
		}
		id := uuid.New()
		taken = append(taken, models.Named{Id: id, Name: v.NameDb})
		r.attrDrafts.save(id, d.Id, v)
	}
	d.Values.LinkTables = nil
}

// graphTable — таблица снимка g с единственным id из ids.
func graphTable(g models.LinkGraph, ids []uuid.UUID) (models.GraphTable, bool) {
	for _, t := range g.Tables {
		if len(ids) == 1 && t.Id == ids[0] {
			return t, true
		}
	}

	return models.GraphTable{}, false
}
