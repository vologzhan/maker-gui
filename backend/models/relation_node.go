package models

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
)

// Узлы связей в struct модели (дочерний шаблон relation, FAQ 31, 37, 39): связи пишутся по выводу
// Relations; имя из файла переносится по идентичности связи, автоимена пересчитываются.

const (
	relationNamespace = "relation"
	relationName      = "name"
	relationGoType    = "go_type"
	relationTag       = "tag"
	relationJoinFrom  = "join_from"
	relationJoinTo    = "join_to"
)

// RelationNames — ручные имена связей сервиса, снятые до правки таблиц: идентичность → имя.
type RelationNames map[RelationKey]string

// hasRelations — в шаблоне модели есть связи.
func (e *Entity) hasRelations() bool { return e.node.HasNamespace(relationNamespace) }

// RelSchema — схема сервиса для вывода связей: записанные таблицы и колонки (черновики не входят).
func (s *Service) RelSchema() (RelSchema, error) {
	entities, err := s.Entities()
	if err != nil {
		return RelSchema{}, err
	}

	schema := RelSchema{Tables: make([]RelTable, 0, len(entities))}
	for _, e := range entities {
		attrs, err := e.Attributes()
		if err != nil {
			return RelSchema{}, err
		}
		t := RelTable{Id: e.Id(), Name: e.NameDb(), M2m: e.M2m(), Columns: make([]RelColumn, 0, len(attrs))}
		for _, a := range attrs {
			t.Columns = append(t.Columns, RelColumn{
				Id: a.Id(), Name: a.NameDb(), FkTable: a.FkTable(), FkColumn: a.FkColumn(),
				Unique: a.Unique(), Pk: a.PrimaryKey(), Link: a.Link(),
			})
		}
		schema.Tables = append(schema.Tables, t)
	}

	return schema, nil
}

// fileRelation — связь, записанная в struct модели.
type fileRelation struct {
	node                                *maker.Node
	name, goType, tag, joinFrom, joinTo string
}

// same — поле связи то же: тип, вид и join (имя не сравнивается).
func (f fileRelation) same(r Relation) bool {
	return f.goType == r.GoType && f.tag == r.Tag && f.joinFrom == r.JoinFrom && f.joinTo == r.JoinTo
}

// fileRelations — записанные связи таблиц сервиса по имени таблицы.
func (s *Service) fileRelations() (map[string][]fileRelation, error) {
	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}
	out := map[string][]fileRelation{}
	for _, e := range entities {
		if !e.hasRelations() {
			continue
		}
		nodes, err := e.node.Children(relationNamespace)
		if err != nil {
			return nil, err
		}
		for _, n := range nodes {
			out[e.NameDb()] = append(out[e.NameDb()], fileRelation{
				n, n.ValueString(relationName), n.ValueString(relationGoType), n.ValueString(relationTag),
				n.ValueString(relationJoinFrom), n.ValueString(relationJoinTo),
			})
		}
	}

	return out, nil
}

// ManualRelationNames — имена связей из файлов, заданные вручную (не автоимена, FAQ 39):
// связь опознаётся сопоставлением по таблице, Go-типу и тегу с выводом текущей схемы.
func (s *Service) ManualRelationNames() (RelationNames, error) {
	_, manual, err := s.manualRelations()
	return manual, err
}

// manualRelations — вывод связей текущей схемы с именами из файлов и ручные имена из них.
func (s *Service) manualRelations() ([]Relation, RelationNames, error) {
	schema, err := s.RelSchema()
	if err != nil {
		return nil, nil, err
	}
	files, err := s.fileRelations()
	if err != nil {
		return nil, nil, err
	}

	// два прохода: m2m появляется в выводе, когда известны имена belongs-to связки (их join)
	names := map[RelationKey]string{}
	var rels []Relation
	for range 2 {
		rels = Relations(schema, names)
		for _, r := range rels {
			for _, f := range files[r.Table] {
				if f.same(r) {
					names[r.Key] = f.name
				}
			}
		}
	}
	rels = Relations(schema, names)

	manual := RelationNames{}
	for key, name := range names {
		if !IsAutoName(rels, key, name) {
			manual[key] = name
		}
	}

	return rels, manual, nil
}

// checkRelationNameFree — Go-имя колонки не занято ручным именем связи таблицы (409): два поля
// с одним именем в struct не компилируются, а ручное имя не пересчитывается.
func (e *Entity) checkRelationNameFree(nameDb string) error {
	if !e.hasRelations() {
		return nil
	}
	rels, manual, err := e.service.manualRelations()
	if err != nil {
		return err
	}
	for _, r := range rels {
		if r.Table == e.NameDb() && manual[r.Key] != "" && r.Name == goName(nameDb) {
			return conflict("column '%s' conflicts with relation '%s' in table '%s'", nameDb, r.Name, e.Name())
		}
	}

	return nil
}

// SyncRelations приводит связи в struct моделей к выводу Relations по текущей схеме и ручным
// именам manual; связи без имени не пишутся (FAQ 37). Файл таблицы, у которой связи не
// изменились, не трогается.
func (s *Service) SyncRelations(manual RelationNames) error {
	schema, err := s.RelSchema()
	if err != nil {
		return err
	}
	files, err := s.fileRelations()
	if err != nil {
		return err
	}
	rels := Relations(schema, manual)

	entities, err := s.Entities()
	if err != nil {
		return err
	}
	for _, e := range entities {
		if !e.hasRelations() {
			continue
		}
		var want []fileRelation
		for _, r := range rels {
			if r.Table == e.NameDb() && r.Name != "" {
				want = append(want, fileRelation{nil, r.Name, r.GoType, r.Tag, r.JoinFrom, r.JoinTo})
			}
		}
		if err := e.setRelations(files[e.NameDb()], want); err != nil {
			return err
		}
	}

	return nil
}

// setRelations заменяет связи таблицы на want, если они отличаются от записанных have.
func (e *Entity) setRelations(have, want []fileRelation) error {
	if sameRelations(have, want) {
		return nil
	}
	for _, f := range have {
		if err := f.node.Delete(); err != nil {
			return err
		}
	}
	for _, f := range want {
		values := map[string]string{
			relationName: f.name, relationGoType: f.goType, relationTag: f.tag,
			relationJoinFrom: f.joinFrom, relationJoinTo: f.joinTo,
		}
		if _, err := e.node.CreateChild(relationNamespace, uuid.New(), values); err != nil {
			return err
		}
	}

	return nil
}

func sameRelations(have, want []fileRelation) bool {
	if len(have) != len(want) {
		return false
	}
	for i := range have {
		if have[i].name != want[i].name || have[i].goType != want[i].goType || have[i].tag != want[i].tag ||
			have[i].joinFrom != want[i].joinFrom || have[i].joinTo != want[i].joinTo {
			return false
		}
	}

	return true
}

// ServiceRelations — связи сервиса с именами из файлов (как в дереве и в SyncRelations).
func (s *Service) ServiceRelations() ([]Relation, error) {
	rels, _, err := s.manualRelations()
	return rels, err
}

// RelationId — id связи для API (FAQ 36): UUID v5 от имён сервиса, обеих таблиц связи, FK-колонки или
// связки и стороны (две обратные связи к одной цели из разных таблиц различаются). Не зависит от имени
// связи и от id узлов maker: стабилен между перечитываниями.
func (s *Service) RelationId(rel Relation) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(fmt.Sprintf("relation/%s/%s/%s/%s/%d", s.Name(), rel.Table, rel.Target, rel.Via, rel.Key.Side)))
}

// RelationById — связь сервиса с id; found = false — такой связи нет.
func (s *Service) RelationById(id uuid.UUID) (rel Relation, found bool, err error) {
	rels, err := s.ServiceRelations()
	if err != nil {
		return Relation{}, false, err
	}
	for _, r := range rels {
		if s.RelationId(r) == id {
			return r, true, nil
		}
	}

	return Relation{}, false, nil
}

// CheckRelationName — имя name связи rel не занято Go-именем колонки её таблицы или другой связью
// таблицы (FAQ 46): 409. Пустое имя (автоимя) не проверяется.
func (s *Service) CheckRelationName(rel Relation, name string) error {
	if name == "" {
		return nil
	}
	rels, err := s.ServiceRelations()
	if err != nil {
		return err
	}
	self := s.RelationId(rel)
	for _, r := range rels {
		if r.Table == rel.Table && s.RelationId(r) != self && r.Name == name {
			return conflict("relation '%s' already exists in table '%s'", name, rel.Table)
		}
	}

	schema, err := s.RelSchema()
	if err != nil {
		return err
	}
	if t := findRelTable(schema, rel.Table); t != nil {
		for _, c := range t.Columns {
			if goName(c.Name) == name {
				return conflict("column '%s' conflicts with relation '%s' in table '%s'", c.Name, name, rel.Table)
			}
		}
	}

	return nil
}
