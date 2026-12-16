package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// linkGraph — снимок таблиц и колонок сервиса serviceId для списка связанных сущностей (№18):
// записанные таблицы и колонки, незаписанные таблицы и колонки, черновик поверх записанной
// колонки — второй слой её ссылки, связка-черновик — её цели (draftLinkColumns). За ними — таблицы
// других сервисов с колонками EK на него.
func (r *Repositories) linkGraph(serviceId uuid.UUID) (models.LinkGraph, error) {
	g := models.LinkGraph{ServiceId: serviceId}
	ids := map[string]uuid.UUID{}
	if s, ok := r.services[serviceId]; ok {
		g.Service = s.Name()
		entities, err := s.Entities()
		if err != nil {
			return models.LinkGraph{}, err
		}
		for _, e := range entities {
			ids[e.NameDb()] = e.Id()
		}
		for _, e := range entities {
			if err := r.addWrittenTable(&g, e, false, ids); err != nil {
				return models.LinkGraph{}, err
			}
		}
	}
	for _, d := range r.entityDrafts.children(serviceId) {
		if _, written := r.entities[d.Id]; !written {
			r.addDraftTable(&g, d, ids)
		}
	}
	if err := r.addExternalTables(&g, serviceId, ids); err != nil {
		return models.LinkGraph{}, err
	}
	r.addColumnDrafts(&g, ids)

	return g, nil
}

// addExternalTables — таблицы других сервисов набора, записанные и черновики, у которых колонка или её
// черновик — EK на сервис снимка. На незаписанный сервис ссылок нет.
func (r *Repositories) addExternalTables(g *models.LinkGraph, serviceId uuid.UUID, ids map[string]uuid.UUID) error {
	s, ok := r.services[serviceId]
	if !ok {
		return nil
	}
	services, err := s.Root().Services()
	if err != nil {
		return err
	}
	for _, other := range services {
		if other == s {
			continue
		}
		if err := r.addEkTables(g, s, other, ids); err != nil {
			return err
		}
	}
	r.addEkDraftTables(g, s)

	return nil
}

// addEkTables — записанные таблицы сервиса other, у которых колонка или её черновик — EK на сервис s.
func (r *Repositories) addEkTables(g *models.LinkGraph, s, other *models.Service, ids map[string]uuid.UUID) error {
	entities, err := other.Entities()
	if err != nil {
		return err
	}
	for _, e := range entities {
		attrs, err := e.Attributes()
		if err != nil {
			return err
		}
		written := slices.ContainsFunc(attrs, func(a *models.Attribute) bool { return refersToEk(s, a.Values()) })
		if !written && !r.hasEkDraft(s, e.Id()) {
			continue
		}
		if err := r.addWrittenTable(g, e, true, ids); err != nil {
			return err
		}
	}

	return nil
}

// addEkDraftTables — незаписанные таблицы других сервисов набора с черновиками EK на сервис s.
func (r *Repositories) addEkDraftTables(g *models.LinkGraph, s *models.Service) {
	for _, d := range r.entityDrafts.items {
		_, written := r.entities[d.Id]
		if written || d.ParentId == s.Id() || !r.hasEkDraft(s, d.Id) {
			continue
		}
		if root, err := r.setOfService(d.ParentId); err == nil && root == s.Root() {
			g.Tables = append(g.Tables, models.GraphTable{
				Id: d.Id, Name: d.Values.Name, Draft: true, External: true, Service: r.serviceLabel(d.ParentId),
			})
		}
	}
}

// serviceLabel — имя записанного сервиса или черновика id.
func (r *Repositories) serviceLabel(id uuid.UUID) string {
	if s, ok := r.services[id]; ok {
		return s.Name()
	}
	if d := r.serviceDrafts.find(id); d != nil {
		return d.Values.Name
	}

	return ""
}

func refersToEk(s *models.Service, v models.AttributeValues) bool { return v.Ek.Service == s.Name() }

// hasEkDraft — у таблицы id есть черновик колонки EK на сервис s.
func (r *Repositories) hasEkDraft(s *models.Service, id uuid.UUID) bool {
	return slices.ContainsFunc(r.attrDrafts.children(id), func(d *Draft[models.AttributeValues]) bool {
		return refersToEk(s, d.Values)
	})
}

// externalServices — записанные сервисы таблиц других сервисов снимка g.
func (r *Repositories) externalServices(g models.LinkGraph) []*models.Service {
	var out []*models.Service
	for _, t := range g.Tables {
		e, ok := r.entities[t.Id]
		if ok && t.External && !slices.Contains(out, e.Service()) {
			out = append(out, e.Service())
		}
	}

	return out
}

// refTarget — цель колонки таблицы t со значениями v: таблица сервиса снимка; у EK на таблицу, которой в нём
// нет, — сам сервис.
func refTarget(g *models.LinkGraph, t models.GraphTable, v models.AttributeValues, ids map[string]uuid.UUID) uuid.UUID {
	ref := g.Ref(t, v)
	target := columnTarget(ref, ids)
	if target == uuid.Nil && ref != "" && t.External {
		return g.ServiceId
	}

	return target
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

// addWrittenTable — записанная таблица e; external — она из другого сервиса.
func (r *Repositories) addWrittenTable(g *models.LinkGraph, e *models.Entity, external bool, ids map[string]uuid.UUID) error {
	attrs, err := e.Attributes()
	if err != nil {
		return err
	}
	table := models.GraphTable{Id: e.Id(), Name: e.NameDb(), M2m: e.M2m(), External: external, Service: e.Service().Name()}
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
			Layers: []models.GraphLayer{{Name: v.NameDb, Target: refTarget(g, table, v, ids)}},
		})
	}
	g.Tables = append(g.Tables, table)

	return nil
}

// addDraftTable — незаписанная таблица d; у связки-черновика — её цели как связующие колонки.
func (r *Repositories) addDraftTable(g *models.LinkGraph, d *Draft[models.EntityValues], ids map[string]uuid.UUID) {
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
func (r *Repositories) draftLinkSlot(id uuid.UUID) (*Draft[models.EntityValues], int, bool) {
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
// незаписанные — колонки с меткой draft.
func (r *Repositories) addColumnDrafts(g *models.LinkGraph, ids map[string]uuid.UUID) {
	for _, d := range r.attrDrafts.items {
		table, ok := graphTable(*g, []uuid.UUID{d.ParentId})
		if !ok {
			continue
		}
		layer := models.GraphLayer{Name: d.Values.NameDb, Draft: true, Target: refTarget(g, table, d.Values, ids)}
		if i := columnIndex(g, d.Id); i >= 0 {
			g.Columns[i].Layers = append(g.Columns[i].Layers, layer)
			continue
		}
		g.Columns = append(g.Columns, models.GraphColumn{
			Id: d.Id, Table: d.ParentId, PkRow: d.Values.PkRow, Layers: []models.GraphLayer{layer},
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
