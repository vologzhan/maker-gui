package models

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// LinkAction — выбор в строке списка связанных сущностей.
type LinkAction string

const (
	ActionUnlink LinkAction = "unlink"
	ActionDelete LinkAction = "delete"
	ActionRename LinkAction = "rename"
	ActionKeep   LinkAction = "keep"
)

// LinkKind — что названо в строке: колонка, поле DTO или таблица-связка.
type LinkKind string

const (
	KindColumn LinkKind = "column"
	KindField  LinkKind = "field"
	KindTable  LinkKind = "table"
)

// Link — строка списка (№8, №11). Causes — id корня правки или строк-таблиц, от которых строка
// зависит; Owner — строка-таблица, которой принадлежит колонка (№23). breaks — связующие колонки
// строки-таблицы и их цели: Unlink разрывает те, чья цель удаляется. renames — слои колонки, которые
// переименовывает Rename (OpRenameColumn, OpRenameDraft).
type Link struct {
	Id      uuid.UUID
	Text    string
	NewName string
	M2m     bool
	Draft   bool
	Kind    LinkKind
	Actions []LinkAction
	Default LinkAction
	Causes  []uuid.UUID
	Owner   uuid.UUID
	breaks  []columnTarget
	renames []LinkOpKind
}

type columnTarget struct{ column, target uuid.UUID }

// LinkList — список связанных сущностей правки корня Root и предупреждение о смене типа PK.
type LinkList struct {
	Root    uuid.UUID
	Links   []Link
	Warning PkWarning
}

// PkWarning — смена типа PK пересоздаёт Recreated ссылающихся колонок, их значения теряются (№15);
// NotNull — среди них есть NOT NULL, миграция может не примениться (№24). Нулевое — предупреждения нет.
type PkWarning struct {
	Recreated int
	NotNull   bool
}

// LinkChoice — выбор пользователя в строке Id.
type LinkChoice struct {
	Id     uuid.UUID
	Action LinkAction
}

// LinkOpKind — действие над записью по выбору в списке.
type LinkOpKind string

const (
	OpUnlinkColumn LinkOpKind = "unlink_column"
	OpDeleteColumn LinkOpKind = "delete_column"
	OpDeleteTable  LinkOpKind = "delete_table"
	OpRenameColumn LinkOpKind = "rename_column"
	OpRenameDraft  LinkOpKind = "rename_draft"
	OpRenameTable  LinkOpKind = "rename_table"
	OpUnlinkField  LinkOpKind = "unlink_field"
	OpDeleteField  LinkOpKind = "delete_field"
)

// LinkOp — действие Kind над колонкой (OpRenameDraft — над её черновиком) или таблицей Id; Name — новое имя при переименовании.
type LinkOp struct {
	Kind LinkOpKind
	Id   uuid.UUID
	Name string
}

// DeleteTableLinks — список при удалении таблицы root (№1, №2, №22, №23): обычные FK на неё —
// строки-колонки (Unlink), связки — строки-таблицы (Delete) со своими ссылками. Ссылки самой
// root не входят.
func DeleteTableLinks(g LinkGraph, root uuid.UUID) LinkList {
	return tableLinks(g, root, ActionDelete, false)
}

// DisablePkLinks — список при отключении PK связки root (№13, Р3): как при удалении, но связки
// по умолчанию Unlink, а ссылки root на себя входят — ключ исчезает, таблица остаётся.
func DisablePkLinks(g LinkGraph, root uuid.UUID) LinkList {
	return tableLinks(g, root, ActionUnlink, true)
}

// linkRows — строки списка по id и их порядок (позиция таблицы, позиция колонки; строка-таблица — первой).
type linkRows struct {
	byId  map[uuid.UUID]*Link
	order map[uuid.UUID][2]int
}

func (r *linkRows) add(id uuid.UUID, order [2]int, cause uuid.UUID, row Link) *Link {
	if !r.addCause(id, cause) {
		row.Id, row.Causes = id, []uuid.UUID{cause}
		r.byId[id] = &row
		r.order[id] = order
	}

	return r.byId[id]
}

// addCause — у строки id есть ещё причина cause; false — строки нет.
func (r *linkRows) addCause(id, cause uuid.UUID) bool {
	l, ok := r.byId[id]
	if ok && !slices.Contains(l.Causes, cause) {
		l.Causes = append(l.Causes, cause)
	}

	return ok
}

// tableLinks — обход в ширину от root: каждая таблица раскрывается один раз, повторные пути только
// добавляют причины. self — ссылки root на себя входят в список.
func tableLinks(g LinkGraph, root uuid.UUID, tableDefault LinkAction, self bool) LinkList {
	rows := &linkRows{byId: map[uuid.UUID]*Link{}, order: map[uuid.UUID][2]int{}}
	expanded := map[uuid.UUID]bool{root: true}
	for queue := []uuid.UUID{root}; len(queue) > 0; queue = queue[1:] {
		target := queue[0]
		for ci, c := range g.Columns {
			if !c.refersTo(target) || c.Table == root && !self {
				continue
			}
			table, ti := g.table(c.Table)
			if !c.Link || !table.M2m || c.Table == root {
				rows.add(c.Id, [2]int{ti, ci}, target, columnLink(table, c))
				continue
			}
			l := rows.add(c.Table, [2]int{ti, -1}, target, Link{
				Text: table.Name, M2m: true, Draft: table.Draft, Kind: KindTable,
				Actions: []LinkAction{ActionUnlink, ActionDelete}, Default: tableDefault,
			})
			l.breaks = append(l.breaks, columnTarget{c.Id, target})
			if !expanded[c.Table] {
				expanded[c.Table] = true
				queue = append(queue, c.Table)
			}
		}
	}

	return rows.list(root, g, true)
}

// DtoFieldRef — поле, чей тип ссылается на удаляемый DTO-тип (№7). Path — path-поле request: у него
// только Unlink (Р5). Draft — у поля есть черновик.
type DtoFieldRef struct {
	Id    uuid.UUID
	Text  string
	Draft bool
	Path  bool
}

// DeleteDtoLinks — список при удалении DTO-типа root: строки-поля без вложенности, по умолчанию
// Unlink (№7). Порядок — по тексту, затем по id.
func DeleteDtoLinks(root uuid.UUID, refs []DtoFieldRef) LinkList {
	out := LinkList{Root: root, Links: []Link{}}
	for _, ref := range refs {
		actions := []LinkAction{ActionUnlink, ActionDelete}
		if ref.Path {
			actions = actions[:1]
		}
		out.Links = append(out.Links, Link{
			Id: ref.Id, Text: ref.Text, Draft: ref.Draft, Kind: KindField,
			Actions: actions, Default: ActionUnlink, Causes: []uuid.UUID{root},
		})
	}
	slices.SortFunc(out.Links, func(a, b Link) int {
		return cmp.Or(cmp.Compare(a.Text, b.Text), cmp.Compare(a.Id.String(), b.Id.String()))
	})

	return out
}

// columnLink — строка-колонка: Unlink по умолчанию; у строки PK — только Unlink (Р5).
func columnLink(table GraphTable, c GraphColumn) Link {
	actions := []LinkAction{ActionUnlink, ActionDelete}
	if c.PkRow {
		actions = actions[:1]
	}

	return Link{
		Text: table.Name + "." + c.name(), Draft: c.draft(), Kind: KindColumn,
		Actions: actions, Default: ActionUnlink,
	}
}

// list — строки в стабильном порядке; owners — колонка таблицы, у которой есть строка-таблица,
// получает Owner (только удаление и отключение PK).
func (r *linkRows) list(root uuid.UUID, g LinkGraph, owners bool) LinkList {
	out := LinkList{Root: root}
	for _, l := range r.byId {
		out.Links = append(out.Links, *l)
	}
	slices.SortFunc(out.Links, func(a, b Link) int {
		oa, ob := r.order[a.Id], r.order[b.Id]
		if oa[0] != ob[0] {
			return oa[0] - ob[0]
		}
		return oa[1] - ob[1]
	})
	for i, l := range out.Links {
		if !owners || l.Kind != KindColumn {
			continue
		}
		table := g.Columns[r.order[l.Id][1]].Table
		if _, ok := r.byId[table]; ok {
			out.Links[i].Owner = table
		}
	}

	return out
}

// fires — строка видна и выбранное действие затрагивает зависимые от неё строки.
func fires(visible bool, action LinkAction) bool {
	return visible && (action == ActionDelete || action == ActionRename)
}

// visible — видимые строки при выборе choices (№11, №21, №23): строка видна, если сработала хотя
// бы одна причина (корень — всегда) и не сработал Owner. Сначала до неподвижной точки строки-таблицы
// (Owner у них нет), затем колонки.
func (list LinkList) visible(choices map[uuid.UUID]LinkAction) map[uuid.UUID]bool {
	seen := map[uuid.UUID]bool{}
	fired := func(id uuid.UUID) bool { return id == list.Root || fires(seen[id], choices[id]) }
	causeFired := func(l Link) bool { return slices.ContainsFunc(l.Causes, fired) }
	for changed := true; changed; {
		changed = false
		for _, l := range list.Links {
			if l.Kind == KindTable && !seen[l.Id] && causeFired(l) {
				seen[l.Id], changed = true, true
			}
		}
	}
	for _, l := range list.Links {
		if l.Kind != KindTable {
			seen[l.Id] = causeFired(l) && (l.Owner == uuid.Nil || !fired(l.Owner))
		}
	}

	return seen
}

// Resolve — действия по выбору choices; false — выбор не подходит к списку: набор строк не равен
// видимым, строка повторяется или действие недоступно (№20).
func Resolve(list LinkList, choices []LinkChoice) ([]LinkOp, bool) {
	chosen := map[uuid.UUID]LinkAction{}
	for _, c := range choices {
		if _, dup := chosen[c.Id]; dup {
			return nil, false
		}
		chosen[c.Id] = c.Action
	}
	visible := list.visible(chosen)
	var ops []LinkOp
	matched := 0
	for _, l := range list.Links {
		action, ok := chosen[l.Id]
		if visible[l.Id] != ok {
			return nil, false
		}
		if !ok {
			continue
		}
		if !slices.Contains(l.Actions, action) {
			return nil, false
		}
		matched++
		ops = append(ops, l.ops(action, list.Root, visible, chosen)...)
	}
	if matched != len(chosen) {
		return nil, false
	}

	return ops, true
}

// ops — действия строки l: колонку разорвать или удалить; связку удалить или разорвать её связующие
// колонки, чья цель удаляется (корень или сработавшая строка-таблица).
func (l Link) ops(action LinkAction, root uuid.UUID, visible map[uuid.UUID]bool, chosen map[uuid.UUID]LinkAction) []LinkOp {
	switch {
	case action == ActionKeep:
		return nil
	case action == ActionRename && l.Kind == KindTable:
		return []LinkOp{{OpRenameTable, l.Id, l.NewName}}
	case action == ActionRename:
		var ops []LinkOp
		for _, kind := range l.renames {
			ops = append(ops, LinkOp{kind, l.Id, l.NewName})
		}
		return ops
	case l.Kind == KindTable && action == ActionDelete:
		return []LinkOp{{OpDeleteTable, l.Id, ""}}
	case l.Kind == KindTable:
		var ops []LinkOp
		for _, b := range l.breaks {
			if b.target == root || fires(visible[b.target], chosen[b.target]) {
				ops = append(ops, LinkOp{OpUnlinkColumn, b.column, ""})
			}
		}
		return ops
	case l.Kind == KindField && action == ActionDelete:
		return []LinkOp{{OpDeleteField, l.Id, ""}}
	case l.Kind == KindField:
		return []LinkOp{{OpUnlinkField, l.Id, ""}}
	case action == ActionDelete:
		return []LinkOp{{OpDeleteColumn, l.Id, ""}}
	}

	return []LinkOp{{OpUnlinkColumn, l.Id, ""}}
}

// Version — хэш списка вместе с предупреждением: одинаковый список — одинаковый хэш; показывать
// нечего (нет строк и предупреждения) — пустая строка.
func (list LinkList) Version() string {
	if len(list.Links) == 0 && list.Warning == (PkWarning{}) {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%+v", list)

	return hex.EncodeToString(h.Sum(nil))
}
