// Package sql — генератор SQL-миграций: разница двух схем БД сервиса (FAQ 12, 15).
package sql

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// Schema — таблицы БД сервиса; таблицы и колонки опознаются по id узлов maker.
type Schema struct {
	Tables []Table
}

type Table struct {
	Id      uuid.UUID
	Name    string
	Columns []Column
}

// Column — колонка; Type — тип в БД (serial у int-ключа), FkTable/FkColumn — ссылка,
// Unique — ограничение UNIQUE (у ключа не нужно: он и так уникален).
type Column struct {
	Id       uuid.UUID
	Name     string
	Type     string
	Default  string
	FkTable  string
	FkColumn string
	Nullable bool
	Pk       bool
	Unique   bool
}

// unique — колонка с ограничением UNIQUE в БД.
func unique(c *Column) bool { return c.Unique && !c.Pk }

// Diff — миграция от base к cur: up переводит base в cur, down — обратно.
// Переименования распознаются по id; пустая разница — пустые строки. Таблица или колонка,
// удалённая и созданная заново с тем же именем (новый id), — другая: сначала DROP, потом создание.
func Diff(base, cur Schema) (up, down string) {
	pairs, _ := orderPairs(pairTables(base, cur))

	back := make([]tablePair, len(pairs))
	for i, p := range pairs {
		back[len(pairs)-1-i] = p.reverse()
	}

	return render(pairs, newRefs(base), newRefs(cur)), render(back, newRefs(cur), newRefs(base))
}

// tablePair — таблица до (old) и после (new); nil — таблицы нет.
type tablePair struct {
	old, new *Table
	columns  []columnPair
}

type columnPair struct {
	old, new *Column
}

func (p tablePair) reverse() tablePair {
	columns := make([]columnPair, len(p.columns))
	for i, c := range p.columns {
		columns[i] = columnPair{c.new, c.old}
	}
	return tablePair{p.new, p.old, columns}
}

// pairTables — таблицы cur в их порядке (с парой из base по id), затем удалённые.
func pairTables(base, cur Schema) []tablePair {
	var out []tablePair
	for i := range cur.Tables {
		t := &cur.Tables[i]
		old := findTable(base, t.Id)
		out = append(out, tablePair{old, t, pairColumns(old, t)})
	}
	for i := range base.Tables {
		t := &base.Tables[i]
		if findTable(cur, t.Id) == nil {
			out = append(out, tablePair{t, nil, pairColumns(t, nil)})
		}
	}
	return out
}

func pairColumns(old, cur *Table) []columnPair {
	var out []columnPair
	if cur != nil {
		for i := range cur.Columns {
			c := &cur.Columns[i]
			out = append(out, columnPair{findColumn(old, c.Id), c})
		}
	}
	if old != nil {
		for i := range old.Columns {
			c := &old.Columns[i]
			if findColumn(cur, c.Id) == nil {
				out = append(out, columnPair{c, nil})
			}
		}
	}
	return out
}

func findTable(s Schema, id uuid.UUID) *Table {
	for i := range s.Tables {
		if s.Tables[i].Id == id {
			return &s.Tables[i]
		}
	}
	return nil
}

func findColumn(t *Table, id uuid.UUID) *Column {
	if t == nil {
		return nil
	}
	for i := range t.Columns {
		if t.Columns[i].Id == id {
			return &t.Columns[i]
		}
	}
	return nil
}

// refs — ссылки FK по именам → id таблицы и колонки: переименование цели
// FK не считается сменой ссылки.
type refs map[[2]string][2]uuid.UUID

func newRefs(s Schema) refs {
	r := refs{}
	for _, t := range s.Tables {
		for _, c := range t.Columns {
			r[[2]string{t.Name, c.Name}] = [2]uuid.UUID{t.Id, c.Id}
		}
	}
	return r
}

// target — опознанная цель FK колонки; неизвестная цель — по именам.
func (r refs) target(c *Column) string {
	if c.FkTable == "" {
		return ""
	}
	if ids, ok := r[[2]string{c.FkTable, c.FkColumn}]; ok {
		return ids[0].String() + "." + ids[1].String()
	}
	return c.FkTable + "." + c.FkColumn
}

// cuts — ссылки, разорванные ради порядка таблиц при цикле: deferred — новые колонки (по id),
// чьё ограничение FK ставится после всех правок; predropped — прежние колонки удаляемых
// таблиц, чьё ограничение снимается до всех правок.
type cuts struct {
	deferred, predropped map[uuid.UUID]bool
}

// orderPairs — порядок таблиц, при котором ссылки не мешают: новая или переименованная
// таблица — раньше ссылающихся на неё, удаляемая — позже ссылавшихся на неё. Порядок
// стабильный; цикл ссылок разрывается у первой таблицы, чьё имя уже свободно.
func orderPairs(pairs []tablePair) ([]tablePair, cuts) {
	c := cuts{map[uuid.UUID]bool{}, map[uuid.UUID]bool{}}
	retaken := retakenNames(pairs)
	placed := make([]bool, len(pairs))
	out := make([]tablePair, 0, len(pairs))
	for len(out) < len(pairs) {
		next := -1
		for i := range pairs {
			if !placed[i] && len(waitsFor(pairs, placed, retaken, i)) == 0 {
				next = i
				break
			}
		}
		if next < 0 {
			next = nextInCycle(pairs, placed)
			c.cut(pairs, waitsFor(pairs, placed, retaken, next), next)
		}
		placed[next] = true
		out = append(out, pairs[next])
	}
	return out, c
}

// waitsFor — ещё не поставленные таблицы, которые должны идти раньше pairs[i].
func waitsFor(pairs []tablePair, placed []bool, retaken map[string]bool, i int) []int {
	var out []int
	for j := range pairs {
		if j != i && !placed[j] && before(pairs[j], pairs[i], retaken) {
			out = append(out, j)
		}
	}
	return out
}

// nextInCycle — первая не поставленная таблица, чьё имя уже свободно: ссылку можно поставить
// отдельно, а занятое имя — нет. Обмен именами не разрывается — просто первая.
func nextInCycle(pairs []tablePair, placed []bool) int {
	for i := range pairs {
		if placed[i] {
			continue
		}
		busy := false
		for j := range pairs {
			busy = busy || j != i && !placed[j] && freesName(pairs[j], pairs[i])
		}
		if !busy {
			return i
		}
	}
	return slices.Index(placed, false)
}

// freesName — q удаляется или переименовывается, а её прежнее имя получает p.
func freesName(q, p tablePair) bool {
	return q.old != nil && p.new != nil && p.new.Name == q.old.Name && (q.new == nil || q.new.Name != q.old.Name)
}

// retakenNames — имена удаляемых таблиц, которые получают другие таблицы. Ссылки остающихся
// таблиц на них снимаются до всех правок и ставятся после (detachedFks).
func retakenNames(pairs []tablePair) map[string]bool {
	out := map[string]bool{}
	for _, q := range pairs {
		if q.new == nil && slices.ContainsFunc(pairs, func(p tablePair) bool { return freesName(q, p) }) {
			out[q.old.Name] = true
		}
	}
	return out
}

// before — q должна идти раньше p: q освобождает имя для p, p ставит ссылку на новую или
// переименованную q, либо p удаляется, а q ссылалась на неё.
func before(q, p tablePair, retaken map[string]bool) bool {
	if freesName(q, p) {
		return true
	}
	if p.new != nil && q.new != nil && (q.old == nil || q.old.Name != q.new.Name) {
		return slices.ContainsFunc(p.columns, func(c columnPair) bool {
			if c.new == nil || c.new.FkTable != q.new.Name {
				return false
			}
			if c.old != nil && retaken[c.old.FkTable] {
				return false
			}
			// ссылка была и раньше — на ту же таблицу под прежним именем
			return c.old == nil || q.old == nil || c.old.FkTable != q.old.Name
		})
	}
	if p.new == nil && q.old != nil && (q.new == nil || !retaken[p.old.Name]) {
		return referencesTable(q.old, p.old.Name)
	}
	return false
}

func referencesTable(t *Table, name string) bool {
	return slices.ContainsFunc(t.Columns, func(c Column) bool { return c.FkTable == name })
}

// cut разрывает ссылки между pairs[i] и таблицами waits, которые должны были идти раньше.
func (c cuts) cut(pairs []tablePair, waits []int, i int) {
	p := pairs[i]
	for _, j := range waits {
		q := pairs[j]
		if p.new != nil {
			for _, col := range p.new.Columns {
				if q.new != nil && col.FkTable == q.new.Name {
					c.deferred[col.Id] = true
				}
			}
			continue
		}
		for _, col := range q.old.Columns {
			if col.FkTable == p.old.Name {
				c.predropped[col.Id] = true
			}
		}
	}
}

// renderer — SQL перехода old → new; detached — колонки (по id), чьи FK ссылаются
// на пересоздаваемые или удаляемые из оставшейся таблицы колонки или на удаляемую таблицу, чьё
// имя получает другая: ограничение снимается до
// всех правок и ставится после (иначе DROP COLUMN цели падает на зависимом ограничении);
// cuts — ссылки, разорванные ради порядка таблиц, и ссылки на колонки, добавляемые в
// существующую таблицу (ставятся после всех правок, Р8).
type renderer struct {
	oldRefs, newRefs refs
	detached         map[uuid.UUID]bool
	cuts             cuts
}

func render(pairs []tablePair, oldRefs, newRefs refs) string {
	pairs, cuts := orderPairs(pairs)
	deferAddedTargets(pairs, newRefs, cuts.deferred)
	r := &renderer{oldRefs, newRefs, detachedFks(pairs, oldRefs), cuts}

	var sqls []string
	for _, p := range pairs {
		sqls = append(sqls, r.dropDetached(p)...)
	}
	for _, p := range pairs {
		sqls = append(sqls, r.renderTable(p)...)
	}
	for _, p := range pairs {
		sqls = append(sqls, r.addDetached(p)...)
	}
	if len(sqls) == 0 {
		return ""
	}
	return strings.Join(sqls, ";\n") + ";"
}

func (r *renderer) renderTable(p tablePair) []string {
	switch {
	case p.old == nil:
		return []string{createTable(r.withoutDeferred(p.new))}
	case p.new == nil:
		return []string{"DROP TABLE " + escape(p.old.Name)}
	}

	var sqls []string
	name := escape(p.new.Name)
	if p.old.Name != p.new.Name {
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s RENAME TO %s", escape(p.old.Name), name))
		// ключа у таблицы может не быть: переименовывать нечего
		if hasPk(p.old) {
			sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s RENAME CONSTRAINT %s TO %s", name, pkeyName(p.old.Name), pkeyName(p.new.Name)))
		}
	}

	// ключ снимается до изменения колонок, ставится после: ключ может перейти к другим колонкам
	dropPk, addPk := keyChanges(p)
	sqls = append(sqls, dropPk...)

	// сначала удаление, затем правки, затем добавление: удалённое или переименованное
	// имя освобождается до того, как его займёт другая колонка
	for _, stage := range []func(columnPair) bool{
		func(c columnPair) bool { return c.new == nil },
		func(c columnPair) bool { return c.old != nil && c.new != nil },
		func(c columnPair) bool { return c.old == nil },
	} {
		for _, c := range p.columns {
			if stage(c) {
				sqls = append(sqls, r.alterColumn(p, c)...)
			}
		}
	}

	return append(sqls, addPk...)
}

func (r *renderer) alterColumn(p tablePair, c columnPair) []string {
	name := escape(p.new.Name)
	switch {
	case c.old == nil:
		def := *c.new
		if r.cuts.deferred[c.new.Id] {
			def.FkTable = ""
		}
		return []string{fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", name, columnDefinition(p.new.Name, &def, inlinePk(p.new)))}
	case c.new == nil:
		return []string{fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", name, escape(c.old.Name))}
	case recreate(c):
		def := *c.new
		if r.detached[c.old.Id] || r.cuts.deferred[c.new.Id] {
			// ссылка ставится после всех правок: цель тоже может пересоздаваться позже
			def.FkTable = ""
		}
		return []string{
			fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", name, escape(c.old.Name)),
			fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", name, columnDefinition(p.new.Name, &def, inlinePk(p.new))),
		}
	}

	var sqls []string
	column := escape(c.new.Name)
	alter := func(format string, args ...any) {
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s ", name, column)+fmt.Sprintf(format, args...))
	}

	if c.old.Name != c.new.Name {
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", name, escape(c.old.Name), column))
	}
	if c.old.Nullable != c.new.Nullable {
		if c.new.Nullable {
			alter("DROP NOT NULL")
		} else {
			alter("SET NOT NULL")
		}
	}

	typeChanged := alterType(c.old.Type) != alterType(c.new.Type)
	defaultChanged := c.old.Default != c.new.Default
	// уход с serial: default nextval и последовательность больше не нужны
	leaveSerial := c.old.Type == "serial" && c.new.Type != "serial"
	// default снимается до смены типа: иначе Postgres приводит его к новому типу
	dropDefault := leaveSerial || defaultChanged && c.old.Default != "" && (c.new.Default == "" || typeChanged)
	if dropDefault {
		alter("DROP DEFAULT")
	}
	if typeChanged {
		// USING — явное приведение: без него Postgres принимает только неявные (varchar → integer нет)
		alter("TYPE %s USING %s::%s", alterType(c.new.Type), column, alterType(c.new.Type))
	}
	if leaveSerial {
		sqls = append(sqls, "DROP SEQUENCE IF EXISTS "+escape(p.old.Name+"_"+c.old.Name+"_seq"))
	}
	// приход в serial (int-колонка стала ключом): последовательность, как у serial,
	// продолжает существующие значения
	enterSerial := c.old.Type != "serial" && c.new.Type == "serial"
	if enterSerial {
		seq := escape(p.new.Name + "_" + c.new.Name + "_seq")
		sqls = append(sqls, fmt.Sprintf("CREATE SEQUENCE %s OWNED BY %s.%s", seq, name, column))
		alter("SET DEFAULT nextval('%s')", seq)
		sqls = append(sqls, fmt.Sprintf("SELECT setval('%s', COALESCE(MAX(%s), 0) + 1, false) FROM %s", seq, column, name))
	}
	if c.new.Default != "" && !enterSerial && (defaultChanged || dropDefault) {
		alter("SET DEFAULT %s", c.new.Default)
	}

	sqls = append(sqls, alterUnique(p, c)...)

	return append(sqls, r.alterFk(p, c)...)
}

// alterUnique — UNIQUE ставится и снимается по флагу; при переименовании таблицы или
// колонки ограничение переименовывается (Postgres по умолчанию имени не меняет).
func alterUnique(p tablePair, c columnPair) []string {
	name := escape(p.new.Name)
	oldKey, newKey := uniqueName(p.old.Name, c.old.Name), uniqueName(p.new.Name, c.new.Name)
	switch {
	case unique(c.old) && unique(c.new):
		if oldKey != newKey {
			return []string{fmt.Sprintf("ALTER TABLE %s RENAME CONSTRAINT %s TO %s", name, oldKey, newKey)}
		}
	case unique(c.old):
		return []string{fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", name, oldKey)}
	case unique(c.new):
		return []string{fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s UNIQUE (%s)", name, newKey, escape(c.new.Name))}
	}

	return nil
}

// alterFk — смена ссылки пересоздаёт ограничение; при той же ссылке и новом
// имени таблицы или колонки ограничение переименовывается.
func (r *renderer) alterFk(p tablePair, c columnPair) []string {
	if r.detached[c.old.Id] {
		return nil
	}
	name := escape(p.new.Name)
	oldFk, newFk := fkeyName(p.old.Name, c.old.Name), fkeyName(p.new.Name, c.new.Name)

	if r.oldRefs.target(c.old) == r.newRefs.target(c.new) {
		if c.new.FkTable != "" && oldFk != newFk {
			return []string{fmt.Sprintf("ALTER TABLE %s RENAME CONSTRAINT %s TO %s", name, oldFk, newFk)}
		}
		return nil
	}

	var sqls []string
	if c.old.FkTable != "" {
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", name, oldFk))
	}
	if c.new.FkTable != "" && !r.cuts.deferred[c.new.Id] {
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s",
			name, newFk, escape(c.new.Name), reference(c.new)))
	}
	return sqls
}

// detachedFks — колонки с FK на колонку, которую переход пересоздаёт (recreate) или удаляет
// из оставшейся таблицы (Р8), и колонки оставшихся таблиц с FK на удаляемую таблицу, чьё имя
// получает другая.
func detachedFks(pairs []tablePair, oldRefs refs) map[uuid.UUID]bool {
	gone := map[uuid.UUID]bool{}
	for _, p := range pairs {
		for _, c := range p.columns {
			if recreate(c) || p.new != nil && c.old != nil && c.new == nil {
				gone[c.old.Id] = true
			}
		}
	}

	retaken := retakenNames(pairs)
	detached := map[uuid.UUID]bool{}
	for _, p := range pairs {
		for _, c := range p.columns {
			if c.old == nil || c.old.FkTable == "" {
				continue
			}
			if p.new != nil && retaken[c.old.FkTable] {
				detached[c.old.Id] = true
			}
			if ids, ok := oldRefs[[2]string{c.old.FkTable, c.old.FkColumn}]; ok && gone[ids[1]] {
				detached[c.old.Id] = true
			}
		}
	}
	return detached
}

// deferAddedTargets добавляет в deferred колонки с FK на колонку, которую переход добавляет в
// существующую таблицу (Р8): ограничение ставится после всех правок, когда цель уже есть.
func deferAddedTargets(pairs []tablePair, newRefs refs, deferred map[uuid.UUID]bool) {
	added := map[uuid.UUID]bool{}
	for _, p := range pairs {
		for _, c := range p.columns {
			if p.old != nil && c.old == nil {
				added[c.new.Id] = true
			}
		}
	}
	for _, p := range pairs {
		for _, c := range p.columns {
			if c.new == nil || c.new.FkTable == "" {
				continue
			}
			if ids, ok := newRefs[[2]string{c.new.FkTable, c.new.FkColumn}]; ok && added[ids[1]] {
				deferred[c.new.Id] = true
			}
		}
	}
}

// withoutDeferred — таблица без ссылок, которые ставятся после всех правок.
func (r *renderer) withoutDeferred(t *Table) *Table {
	out := *t
	out.Columns = slices.Clone(t.Columns)
	for i := range out.Columns {
		if r.cuts.deferred[out.Columns[i].Id] {
			out.Columns[i].FkTable = ""
		}
	}
	return &out
}

// dropDetached — снятие FK отсоединяемых колонок и колонок с разорванной ссылкой по
// прежним именам (до всех правок).
func (r *renderer) dropDetached(p tablePair) []string {
	var sqls []string
	for _, c := range p.columns {
		if c.old != nil && (r.detached[c.old.Id] || r.cuts.predropped[c.old.Id]) {
			sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", escape(p.old.Name), fkeyName(p.old.Name, c.old.Name)))
		}
	}
	return sqls
}

// addDetached — возврат FK отсоединённых колонок, оставшихся со ссылкой (после всех правок).
func (r *renderer) addDetached(p tablePair) []string {
	var sqls []string
	for _, c := range p.columns {
		if c.new == nil || c.new.FkTable == "" {
			continue
		}
		if !r.cuts.deferred[c.new.Id] && (c.old == nil || !r.detached[c.old.Id]) {
			continue
		}
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s",
			escape(p.new.Name), fkeyName(p.new.Name, c.new.Name), escape(c.new.Name), reference(c.new)))
	}
	return sqls
}

// keyChanges — снятие и постановка ключа таблицы (одиночного или составного, FAQ 29).
// Удаляемая или пересоздаваемая колонка ключа уносит ограничение с собой; одиночный ключ
// новой или пересоздаваемой колонки ставится в её определении.
func keyChanges(p tablePair) (drop, add []string) {
	oldPk, newPk := pkColumns(p.old), pkColumns(p.new)
	changed := !slices.Equal(columnIds(oldPk), columnIds(newPk))
	oldGone := slices.ContainsFunc(p.columns, func(c columnPair) bool {
		return c.old != nil && c.old.Pk && (c.new == nil || recreate(c))
	})
	inlined := len(newPk) == 1 && slices.ContainsFunc(p.columns, func(c columnPair) bool {
		return c.new == newPk[0] && (c.old == nil || recreate(c))
	})

	name := escape(p.new.Name)
	if len(oldPk) > 0 && changed && !oldGone {
		drop = append(drop, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", name, pkeyName(p.new.Name)))
	}
	if len(newPk) > 0 && (changed || oldGone) && !inlined {
		add = append(add, fmt.Sprintf("ALTER TABLE %s ADD %s", name, pkConstraint(p.new.Name, newPk)))
	}
	return drop, add
}

// pkColumns — колонки ключа таблицы в порядке таблицы; nil-таблица — без ключа.
func pkColumns(t *Table) []*Column {
	if t == nil {
		return nil
	}
	var out []*Column
	for i := range t.Columns {
		if t.Columns[i].Pk {
			out = append(out, &t.Columns[i])
		}
	}
	return out
}

func columnIds(columns []*Column) []uuid.UUID {
	out := make([]uuid.UUID, len(columns))
	for i, c := range columns {
		out[i] = c.Id
	}
	return out
}

// pkConstraint — табличное ограничение ключа: CONSTRAINT <t>_pkey PRIMARY KEY (a,b).
func pkConstraint(table string, pk []*Column) string {
	names := make([]string, len(pk))
	for i, c := range pk {
		names[i] = escape(c.Name)
	}
	return fmt.Sprintf("CONSTRAINT %s PRIMARY KEY (%s)", pkeyName(table), strings.Join(names, ","))
}

// inlinePk — ключ пишется в определении колонки: он одиночный.
func inlinePk(t *Table) bool { return len(pkColumns(t)) == 1 }

func hasPk(t *Table) bool {
	return slices.ContainsFunc(t.Columns, func(c Column) bool { return c.Pk })
}

// recreate — смена типа без приведения в Postgres (integer ↔ uuid): колонка
// удаляется и добавляется заново, значения берутся из default (serial,
// gen_random_uuid()). Прежние значения теряются — иначе такую правку не выполнить.
func recreate(c columnPair) bool {
	if c.old == nil || c.new == nil {
		return false
	}
	o, n := alterType(c.old.Type), alterType(c.new.Type)
	return o == "uuid" && n == "integer" || o == "integer" && n == "uuid"
}

// alterType — тип для ALTER TYPE: serial там не бывает, у колонки остаётся integer
// без последовательности.
func alterType(t string) string {
	if t == "serial" {
		return "integer"
	}
	return t
}

func createTable(t *Table) string {
	columns := make([]string, len(t.Columns))
	for i := range t.Columns {
		columns[i] = columnDefinition(t.Name, &t.Columns[i], inlinePk(t))
	}
	if pk := pkColumns(t); len(pk) > 1 {
		columns = append(columns, pkConstraint(t.Name, pk))
	}
	return fmt.Sprintf("CREATE TABLE %s (%s)", escape(t.Name), strings.Join(columns, ","))
}

// columnDefinition — определение колонки; inline — одиночный ключ пишется здесь, составной — отдельно.
func columnDefinition(table string, c *Column, inline bool) string {
	var buf strings.Builder
	buf.WriteString(escape(c.Name) + " " + c.Type)
	if c.Default != "" {
		buf.WriteString(" DEFAULT " + c.Default)
	}
	if c.Pk && inline {
		buf.WriteString(" CONSTRAINT " + pkeyName(table) + " PRIMARY KEY")
	} else if !c.Nullable {
		buf.WriteString(" NOT NULL")
	}
	if unique(c) {
		buf.WriteString(" CONSTRAINT " + uniqueName(table, c.Name) + " UNIQUE")
	}
	if c.FkTable != "" {
		buf.WriteString(" CONSTRAINT " + fkeyName(table, c.Name) + " REFERENCES " + reference(c))
	}
	return buf.String()
}

func reference(c *Column) string {
	return fmt.Sprintf("%s (%s)", escape(c.FkTable), escape(c.FkColumn))
}

// pkeyName, fkeyName — имена ограничений, которые Postgres даёт по умолчанию.
func pkeyName(table string) string           { return table + "_pkey" }
func fkeyName(table, column string) string   { return table + "_" + column + "_fkey" }
func uniqueName(table, column string) string { return table + "_" + column + "_key" }

// reserved — слова, которые в именах нужно брать в кавычки.
var reserved = []string{"user", "default", "type", "order", "group", "table", "select", "limit"}

func escape(w string) string {
	if slices.Contains(reserved, w) {
		return `"` + w + `"`
	}
	return w
}
