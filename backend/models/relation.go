package models

import (
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
)

// Связи bun (FAQ 31–39) выводятся чистой функцией из схемы сервиса: таблицы, PK,
// FK-колонки с целью и unique, флаг m2m и связующие колонки.

// RelSchema — схема сервиса для вывода связей.
type RelSchema struct {
	Tables []RelTable
}

type RelTable struct {
	Id      uuid.UUID
	Name    string
	M2m     bool
	Columns []RelColumn
}

// RelColumn — колонка; FkTable/FkColumn — цель FK, Link — связующая колонка связки.
type RelColumn struct {
	Id       uuid.UUID
	Name     string
	FkTable  string
	FkColumn string
	Unique   bool
	Pk       bool
	Link     bool
}

// Виды связей bun.
const (
	RelBelongsTo = "belongs-to"
	RelHasOne    = "has-one"
	RelHasMany   = "has-many"
	RelM2m       = "m2m"
)

// Стороны связи: у FK-колонки — belongs-to в её таблице и обратная в цели;
// у связки — m2m в цели первой и второй связующей колонки.
const (
	SideOwner   = 0
	SideReverse = 1
	SideFirst   = 1
	SideSecond  = 2
)

// RelationKey — идентичность связи: FK-колонка или связка (id узла) и сторона.
// Id узлов maker меняются при каждом чтении — годится в пределах одной правки.
type RelationKey struct {
	Source uuid.UUID
	Side   int
}

// Relation — связь таблицы Table: поле Name GoType `bun:"Tag"`.
type Relation struct {
	Key    RelationKey
	Table  string
	Kind   string
	Target string
	// Via — FK-колонка (belongs-to, has-*) или связка (m2m)
	Via    string
	GoType string
	Tag    string
	// AutoName — автоимя; пусто — имя задаётся вручную (FAQ 33, 46)
	AutoName string
	// Name — заданное имя или автоимя; пусто — связь в код не пишется (FAQ 37)
	Name string
	// raw — автоимя до проверки коллизий
	raw string
}

// Relations — связи всех таблиц схемы в порядке таблиц и колонок (m2m — последними).
// names — заданные имена по идентичности; пустое или отсутствующее — автоимя (FAQ 45).
// m2m выводится, только если у связки есть имена обоих belongs-to: их использует join.
func Relations(s RelSchema, names map[RelationKey]string) []Relation {
	base := fkRelations(s)
	resolveNames(base, s, names)

	all := append(base, m2mRelations(s, base)...)
	resolveNames(all, s, names)

	return all
}

// IsAutoName — имя связи key автоматическое: пусто или равно автоимени в prev — связях
// прежней схемы (FAQ 39); тогда при правке оно пересчитывается.
func IsAutoName(prev []Relation, key RelationKey, name string) bool {
	if name == "" {
		return true
	}
	for _, r := range prev {
		if r.Key == key {
			return r.AutoName != "" && r.AutoName == name
		}
	}

	return false
}

// fkRelations — belongs-to каждой FK-колонки и обратная сторона обычных (не связующих) FK.
func fkRelations(s RelSchema) []Relation {
	var out []Relation
	for _, t := range s.Tables {
		for _, c := range t.Columns {
			target := findRelTable(s, c.FkTable)
			if c.FkTable == "" || target == nil {
				continue
			}
			out = append(out, Relation{
				Key: RelationKey{c.Id, SideOwner}, Table: t.Name, Kind: RelBelongsTo, Target: target.Name, Via: c.Name,
				GoType: "*" + goName(target.Name), Tag: "rel:belongs-to,join:" + c.Name + "=" + c.FkColumn,
				raw: belongsToName(c.Name),
			})
			if !c.Link {
				out = append(out, reverseRelation(t, c, target))
			}
		}
	}

	return out
}

// reverseRelation — обратная сторона FK в цели: has-one у unique, иначе has-many (FAQ 33, 34, 38).
// Самоссылка и несколько FK таблицы на одну цель — без автоимени.
func reverseRelation(t RelTable, c RelColumn, target *RelTable) Relation {
	r := Relation{
		Key: RelationKey{c.Id, SideReverse}, Table: target.Name, Kind: RelHasMany, Target: t.Name, Via: c.Name,
		GoType: "[]" + goName(t.Name), raw: plural(goName(t.Name)),
	}
	if c.Unique {
		r.Kind, r.GoType, r.raw = RelHasOne, "*"+goName(t.Name), goName(t.Name)
	}
	r.Tag = "rel:" + r.Kind + ",join:" + c.FkColumn + "=" + c.Name
	if t.Name == target.Name || countFks(t, target.Name) > 1 {
		r.raw = ""
	}

	return r
}

// m2mRelations — m2m в целях связующих колонок связок, у которых заданы имена обоих belongs-to (FAQ 35).
func m2mRelations(s RelSchema, base []Relation) []Relation {
	var out []Relation
	for _, t := range s.Tables {
		links := linkColumns(t)
		if !t.M2m || len(links) != LinkSlots {
			continue
		}
		a, b := links[0], links[1]
		nameA := relationByKey(base, RelationKey{a.Id, SideOwner}).Name
		nameB := relationByKey(base, RelationKey{b.Id, SideOwner}).Name
		if nameA == "" || nameB == "" || findRelTable(s, a.FkTable) == nil || findRelTable(s, b.FkTable) == nil {
			continue
		}
		suffix := ""
		if countLinkTables(s, a.FkTable, b.FkTable) > 1 {
			suffix = "By" + goName(t.Name)
		}
		out = append(out,
			m2mRelation(t, RelationKey{t.Id, SideFirst}, a, b, nameA, nameB, suffix),
			m2mRelation(t, RelationKey{t.Id, SideSecond}, b, a, nameB, nameA, suffix))
	}

	return out
}

// m2mRelation — m2m в цели this к цели other. Самоссылка — мн. число имени FK другой стороны.
func m2mRelation(t RelTable, key RelationKey, this, other RelColumn, thisName, otherName, suffix string) Relation {
	base := goName(other.FkTable)
	if this.FkTable == other.FkTable {
		base = belongsToBase(other.Name)
		if base == "" {
			base = goName(other.Name)
		}
	}

	return Relation{
		Key: key, Table: this.FkTable, Kind: RelM2m, Target: other.FkTable, Via: t.Name,
		GoType: "[]" + goName(other.FkTable), Tag: "m2m:" + t.Name + ",join:" + thisName + "=" + otherName,
		raw: plural(base) + suffix,
	}
}

// resolveNames — автоимена без коллизий (FAQ 46) и итоговые имена.
func resolveNames(rels []Relation, s RelSchema, names map[RelationKey]string) {
	for i := range rels {
		rels[i].AutoName = rels[i].raw
	}
	taken := map[[2]string]int{}
	for _, t := range s.Tables {
		for _, c := range t.Columns {
			taken[[2]string{t.Name, goName(c.Name)}]++
		}
	}
	for _, r := range rels {
		if r.AutoName != "" {
			taken[[2]string{r.Table, r.AutoName}]++
		}
	}
	for i := range rels {
		r := &rels[i]
		if r.AutoName != "" && taken[[2]string{r.Table, r.AutoName}] > 1 {
			r.AutoName = ""
		}
		r.Name = r.AutoName
		if name := names[r.Key]; name != "" {
			r.Name = name
		}
	}
}

func relationByKey(rels []Relation, key RelationKey) Relation {
	for _, r := range rels {
		if r.Key == key {
			return r
		}
	}

	return Relation{}
}

func findRelTable(s RelSchema, name string) *RelTable {
	for i := range s.Tables {
		if s.Tables[i].Name == name {
			return &s.Tables[i]
		}
	}

	return nil
}

func linkColumns(t RelTable) []RelColumn {
	var out []RelColumn
	for _, c := range t.Columns {
		if c.Link && c.FkTable != "" {
			out = append(out, c)
		}
	}

	return out
}

// countFks — обычные FK таблицы t на таблицу target.
func countFks(t RelTable, target string) int {
	n := 0
	for _, c := range t.Columns {
		if !c.Link && c.FkTable == target {
			n++
		}
	}

	return n
}

// countLinkTables — связки между таблицами a и b (в любом порядке).
func countLinkTables(s RelSchema, a, b string) int {
	n := 0
	for _, t := range s.Tables {
		links := linkColumns(t)
		if !t.M2m || len(links) != LinkSlots {
			continue
		}
		x, y := links[0].FkTable, links[1].FkTable
		if x == a && y == b || x == b && y == a {
			n++
		}
	}

	return n
}

// goName — Go-имя struct или поля по имени в БД (как в шаблоне модели).
func goName(name string) string { return strcase.ToPascal(name) }

// belongsToBase — имя FK без суффикса _id/_uuid в Go-написании; пусто — суффикса нет.
func belongsToBase(fk string) string {
	for _, suffix := range []string{"_id", "_uuid"} {
		if base, ok := strings.CutSuffix(fk, suffix); ok && base != "" {
			return goName(base)
		}
	}

	return ""
}

// belongsToName — автоимя belongs-to (FAQ 32): author_id → Author, owner → OwnerRel.
func belongsToName(fk string) string {
	if base := belongsToBase(fk); base != "" {
		return base
	}

	return goName(fk) + "Rel"
}

// plural — английское множественное число: согласная+y → ies, s/x/z/ch/sh → es, иначе s.
func plural(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, "y") && len(lower) > 1 && !strings.ContainsRune("aeiou", rune(lower[len(lower)-2])):
		return name[:len(name)-1] + "ies"
	case strings.HasSuffix(lower, "s"), strings.HasSuffix(lower, "x"), strings.HasSuffix(lower, "z"),
		strings.HasSuffix(lower, "ch"), strings.HasSuffix(lower, "sh"):
		return name + "es"
	}

	return name + "s"
}
