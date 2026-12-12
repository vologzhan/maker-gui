package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// linkGraph — снимок таблиц и колонок сервиса serviceId для списка связанных сущностей (№18):
// записанные таблицы и колонки, незаписанные таблицы и колонки, черновик поверх записанной
// колонки — второй слой её ссылки, связка-черновик — её цели (draftLinkColumns).
func (r *Repository) linkGraph(serviceId uuid.UUID) (models.LinkGraph, error) {
	var g models.LinkGraph
	ids := map[string]uuid.UUID{}
	if s, ok := r.services[serviceId]; ok {
		entities, err := s.Entities()
		if err != nil {
			return models.LinkGraph{}, err
		}
		for _, e := range entities {
			ids[e.NameDb()] = e.Id()
		}
		for _, e := range entities {
			if err := r.addWrittenTable(&g, e, ids); err != nil {
				return models.LinkGraph{}, err
			}
		}
	}
	for _, d := range r.entityDrafts.children(serviceId) {
		if _, written := r.entities[d.Id]; !written {
			r.addDraftTable(&g, d, ids)
		}
	}
	r.addColumnDrafts(&g, ids)

	return g, nil
}

// columnTarget — id таблицы-цели слоя колонки по fk_table; uuid.Nil — цели нет.
func columnTarget(ref string, ids map[string]uuid.UUID) uuid.UUID {
	if found := targetId(ref, ids); len(found) > 0 {
		return found[0]
	}

	return uuid.Nil
}

// targetId — id таблицы-цели по fk_table: имя записанной или id черновика таблицы; nil — цели нет.
func targetId(ref string, ids map[string]uuid.UUID) []uuid.UUID {
	if id, ok := ids[ref]; ok {
		return []uuid.UUID{id}
	}
	if models.IsDraftRef(ref) {
		return []uuid.UUID{uuid.MustParse(ref)}
	}

	return nil
}

func (r *Repository) addWrittenTable(g *models.LinkGraph, e *models.Entity, ids map[string]uuid.UUID) error {
	attrs, err := e.Attributes()
	if err != nil {
		return err
	}
	table := models.GraphTable{Id: e.Id(), Name: e.NameDb(), M2m: e.M2m()}
	taken, err := e.TakenColumnNames()
	if err != nil {
		return err
	}
	for _, n := range taken {
		if n.Id == uuid.Nil {
			table.Reserved = append(table.Reserved, n.Name)
		}
	}
	for _, a := range attrs {
		v := a.Values()
		if v.PkRow {
			table.PkName, table.PkType = v.NameDb, v.Type.Name
		}
		g.Columns = append(g.Columns, models.GraphColumn{
			Id: a.Id(), Table: e.Id(), Link: v.Link, PkRow: v.PkRow,
			Layers: []models.GraphLayer{{Name: v.NameDb, Target: columnTarget(v.FkTable, ids)}},
		})
	}
	g.Tables = append(g.Tables, table)

	return nil
}

// addDraftTable — незаписанная таблица d; у связки-черновика — её цели как связующие колонки.
func (r *Repository) addDraftTable(g *models.LinkGraph, d *Draft[models.EntityValues], ids map[string]uuid.UUID) {
	table := models.GraphTable{Id: d.Id, Name: d.Values.Name, M2m: d.Values.M2m, Draft: true}
	for _, a := range r.attrDrafts.children(d.Id) {
		if a.Values.PkRow {
			table.PkName, table.PkType = a.Values.NameDb, a.Values.Type.Name
		}
	}
	g.Tables = append(g.Tables, table)
	for i, target := range d.Values.LinkTables {
		g.Columns = append(g.Columns, models.GraphColumn{
			Id: draftLinkColumnId(d.Id, i), Table: d.Id, Link: true,
			Layers: []models.GraphLayer{{Target: columnTarget(target, ids), Draft: true}},
		})
	}
}

// draftLinkColumnId — id связующей колонки i связки-черновика id: колонок ещё нет, есть цели.
func draftLinkColumnId(id uuid.UUID, i int) uuid.UUID {
	return uuid.NewSHA1(id, []byte{'l', 'i', 'n', 'k', byte('0' + i)})
}

// draftLinkSlot — связка-черновик с целями и номер цели по id её связующей колонки (draftLinkColumnId).
func (r *Repository) draftLinkSlot(id uuid.UUID) (*Draft[models.EntityValues], int, bool) {
	for _, d := range r.entityDrafts.items {
		for i := range d.Values.LinkTables {
			if draftLinkColumnId(d.Id, i) == id {
				return d, i, true
			}
		}
	}

	return nil, 0, false
}

// addColumnDrafts — черновики колонок таблиц снимка: поверх записанной — второй слой имени и цели,
// незаписанные — колонки с меткой draft; связующие колонки связки после Unlink её незаписанной
// цели (Р4) — по признаку черновика.
func (r *Repository) addColumnDrafts(g *models.LinkGraph, ids map[string]uuid.UUID) {
	inGraph := map[uuid.UUID]bool{}
	for _, t := range g.Tables {
		inGraph[t.Id] = true
	}
	for _, d := range r.attrDrafts.items {
		if !inGraph[d.ParentId] {
			continue
		}
		layer := models.GraphLayer{Name: d.Values.NameDb, Draft: true}
		if d.Values.Type.Name == typeconv.ColumnFk {
			layer.Target = columnTarget(d.Values.FkTable, ids)
		}
		if i := columnIndex(g, d.Id); i >= 0 {
			g.Columns[i].Layers = append(g.Columns[i].Layers, layer)
			continue
		}
		g.Columns = append(g.Columns, models.GraphColumn{
			Id: d.Id, Table: d.ParentId, Link: d.Values.Link, PkRow: d.Values.PkRow, Layers: []models.GraphLayer{layer},
		})
	}
}

func columnIndex(g *models.LinkGraph, id uuid.UUID) int {
	for i, c := range g.Columns {
		if c.Id == id {
			return i
		}
	}

	return -1
}
