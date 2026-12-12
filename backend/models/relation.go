package models

import (
	"cmp"
	"strconv"
	"strings"
	"unicode"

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
	// Tag — вид связи в теге bun до join: rel:belongs-to, rel:has-many, m2m:<связка>
	Tag string
	// JoinFrom, JoinTo — стороны join в теге: `bun:"<Tag>,join:<JoinFrom>=<JoinTo>"`
	JoinFrom string
	JoinTo   string
	// AutoName — автоимя; пусто — имя задаётся вручную (FAQ 33, 46)
	AutoName string
	// Name — заданное имя или автоимя; пусто — связь в код не пишется (FAQ 37)
	Name string
	// Warn — причина, по которой автоимя заведомо условное (Warn*): в UI оно серое (подсказкой)
	// с предупреждением, пока не задано своё имя; пусто — автоимя обычное
	Warn string
	// raw — автоимя до проверки коллизий
	raw string
	// joinA, joinB — belongs-to связки, чьи имена m2m берёт в join (JoinFrom, JoinTo)
	joinA, joinB RelationKey
}

// Причины предупреждения у автоимени связи (Relation.Warn).
const (
	// WarnNumbered — несколько FK таблицы на одну цель: Articles1, Articles2
	WarnNumbered = "numbered"
	// WarnSelf — обратная сторона самоссылки: Categories в category
	WarnSelf = "self"
	// WarnSuffix — m2m самоссылки по FK с номером (user_id, user_id_2): Users2 и Users
	WarnSuffix = "suffix"
	// WarnCollision — автоимя занято колонкой или другой связью таблицы: к нему добавлен номер (Author1)
	WarnCollision = "collision"
)

// Relations — связи всех таблиц схемы в порядке таблиц и колонок (m2m — последними).
// names — заданные имена по идентичности; пустое или отсутствующее — автоимя (FAQ 45).
// Имя есть у каждой связи: заведомо условные автоимена помечены Warn. join m2m — итоговые
// имена belongs-to связки.
func Relations(s RelSchema, names map[RelationKey]string) []Relation {
	all := append(fkRelations(s), m2mRelations(s)...)
	resolveNames(all, s, names)
	for i := range all {
		if all[i].Kind == RelM2m {
			all[i].JoinFrom = relationByKey(all, all[i].joinA).Name
			all[i].JoinTo = relationByKey(all, all[i].joinB).Name
		}
	}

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
				GoType: "*" + goName(target.Name), Tag: "rel:" + RelBelongsTo, JoinFrom: c.Name, JoinTo: c.FkColumn,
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
// Автоимя — по таблице (Posts, Profile). Самоссылка — то же (WarnSelf); несколько FK таблицы на
// одну цель — с номером FK по порядку (Articles1, Articles2, WarnNumbered).
func reverseRelation(t RelTable, c RelColumn, target *RelTable) Relation {
	r := Relation{
		Key: RelationKey{c.Id, SideReverse}, Table: target.Name, Kind: RelHasMany, Target: t.Name, Via: c.Name,
		GoType: "[]" + goName(t.Name), raw: plural(goName(t.Name)),
	}
	if c.Unique {
		r.Kind, r.GoType, r.raw = RelHasOne, "*"+goName(t.Name), goName(t.Name)
	}
	r.Tag, r.JoinFrom, r.JoinTo = "rel:"+r.Kind, c.FkColumn, c.Name
	if n := fkIndex(t, c); countFks(t, target.Name) > 1 {
		r.raw += strconv.Itoa(n)
		r.Warn = WarnNumbered
	} else if t.Name == target.Name {
		r.Warn = WarnSelf
	}

	return r
}

// m2mRelations — m2m в целях связующих колонок связок (FAQ 35); join заполняет Relations.
func m2mRelations(s RelSchema) []Relation {
	var out []Relation
	for _, t := range s.Tables {
		links := linkColumns(t)
		if !t.M2m || len(links) != LinkSlots {
			continue
		}
		a, b := links[0], links[1]
		if findRelTable(s, a.FkTable) == nil || findRelTable(s, b.FkTable) == nil {
			continue
		}
		suffix := ""
		if countLinkTables(s, a.FkTable, b.FkTable) > 1 {
			suffix = "By" + goName(t.Name)
		}
		out = append(out,
			m2mRelation(t, RelationKey{t.Id, SideFirst}, a, b, suffix),
			m2mRelation(t, RelationKey{t.Id, SideSecond}, b, a, suffix))
	}

	return out
}

// m2mRelation — m2m в цели this к цели other. Самоссылка — мн. число имени FK другой стороны
// (номер FK — после: user_id_2 → Users2, WarnSuffix у обеих сторон).
func m2mRelation(t RelTable, key RelationKey, this, other RelColumn, suffix string) Relation {
	base := goName(other.FkTable)
	warn := ""
	if this.FkTable == other.FkTable {
		base = belongsToBase(other.Name)
		if base == "" {
			base = goName(other.Name)
		}
		if numberedFk(this.Name) || numberedFk(other.Name) {
			warn = WarnSuffix
		}
	}

	return Relation{
		Key: key, Table: this.FkTable, Kind: RelM2m, Target: other.FkTable, Via: t.Name,
		GoType: "[]" + goName(other.FkTable), Tag: "m2m:" + t.Name, Warn: warn,
		raw:   pluralNumbered(base) + suffix,
		joinA: RelationKey{this.Id, SideOwner}, joinB: RelationKey{other.Id, SideOwner},
	}
}

// resolveNames — автоимена без коллизий (FAQ 46) и итоговые имена. Автоимя, занятое Go-именем
// колонки, другим автоименем или ручным именем другой связи таблицы, получает номер (Author1,
// WarnCollision): поле колонки и ручное имя остаются, у совпавших автоимён номера по порядку.
func resolveNames(rels []Relation, s RelSchema, names map[RelationKey]string) {
	columns := map[[2]string]bool{}
	used := map[[2]string]bool{}
	for _, t := range s.Tables {
		for _, c := range t.Columns {
			columns[[2]string{t.Name, goName(c.Name)}] = true
			used[[2]string{t.Name, goName(c.Name)}] = true
		}
	}
	count := map[[2]string]int{}
	for _, r := range rels {
		count[[2]string{r.Table, r.raw}]++
		used[[2]string{r.Table, r.raw}] = true
	}
	for i := range rels {
		r := &rels[i]
		r.AutoName = r.raw
		if k := [2]string{r.Table, r.raw}; columns[k] || count[k] > 1 {
			r.AutoName = takeNumbered(used, r.Table, r.raw, "", firstNumber(r.Key))
			r.Warn = cmp.Or(r.Warn, WarnCollision)
		}
	}

	// ручные имена — заданные и не равные своему автоимени — тоже занимают имя (FAQ 39)
	manual := map[[2]string]RelationKey{}
	for _, r := range rels {
		if name := names[r.Key]; name != "" && name != r.AutoName {
			manual[[2]string{r.Table, name}] = r.Key
			used[[2]string{r.Table, name}] = true
		}
	}
	for i := range rels {
		r := &rels[i]
		if key, ok := manual[[2]string{r.Table, r.AutoName}]; ok && key != r.Key {
			r.AutoName = takeNumbered(used, r.Table, r.raw, names[r.Key], firstNumber(r.Key))
			r.Warn = cmp.Or(r.Warn, WarnCollision)
		}
		r.Name = cmp.Or(names[r.Key], r.AutoName)
	}
}

// firstNumber — с какого номера нумеруется коллизия автоимени: обратная сторона FK — с 1
// (Articles1, Articles2), остальные связи — с 2 (Author2, FAQ 23).
func firstNumber(key RelationKey) int {
	if key.Side == SideReverse {
		return 1
	}
	return 2
}

// takeNumbered — первое свободное в таблице имя base<first>, base<first+1>…; own (имя самой связи) свободно.
func takeNumbered(used map[[2]string]bool, table, base, own string, first int) string {
	for n := first; ; n++ {
		name := base + strconv.Itoa(n)
		if k := [2]string{table, name}; !used[k] || name == own {
			used[k] = true
			return name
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

// fkIndex — номер FK-колонки c среди обычных FK таблицы t на ту же цель, с 1, по порядку колонок.
func fkIndex(t RelTable, c RelColumn) int {
	n := 0
	for _, x := range t.Columns {
		if !x.Link && x.FkTable == c.FkTable {
			n++
		}
		if x.Id == c.Id {
			return n
		}
	}

	return n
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

// belongsToBase — имя FK без суффикса _id/_uuid в Go-написании; номер после суффикса остаётся
// в конце (user_id_2 → User2); пусто — суффикса нет.
func belongsToBase(fk string) string {
	stem, num := cutNumber(fk)
	for _, suffix := range []string{"_id", "_uuid"} {
		if base, ok := strings.CutSuffix(stem, suffix); ok && base != "" {
			return goName(base) + num
		}
	}

	return ""
}

// numberedFk — имя FK с номером после суффикса _id/_uuid (user_id_2, так maker называет вторую
// связующую колонку самоссылки) или перед ним (user_2_id).
func numberedFk(fk string) bool {
	base := belongsToBase(fk)
	return base != "" && strings.TrimRightFunc(base, unicode.IsDigit) != base
}

// cutNumber — имя без номера в конце (_1) и сам номер; номера нет — имя как есть.
func cutNumber(name string) (string, string) {
	i := strings.LastIndexByte(name, '_')
	if i <= 0 || i == len(name)-1 || strings.IndexFunc(name[i+1:], func(r rune) bool { return !unicode.IsDigit(r) }) >= 0 {
		return name, ""
	}

	return name[:i], name[i+1:]
}

// belongsToName — автоимя belongs-to (FAQ 32): author_id → Author, owner → OwnerRel.
func belongsToName(fk string) string {
	if base := belongsToBase(fk); base != "" {
		return base
	}

	return goName(fk) + "Rel"
}

// pluralNumbered — мн. число имени, номер в конце остаётся последним: User1 → Users1.
func pluralNumbered(name string) string {
	word := strings.TrimRightFunc(name, unicode.IsDigit)
	if word == "" {
		return plural(name)
	}

	return plural(word) + name[len(word):]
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
