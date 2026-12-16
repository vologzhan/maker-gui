package models

import (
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

// LinkKind — что названо в строке или предупреждении.
type LinkKind string

const (
	KindColumn     LinkKind = "column"
	KindField      LinkKind = "field"
	KindTable      LinkKind = "table"
	KindFile       LinkKind = "file"
	KindDto        LinkKind = "dto"
	KindController LinkKind = "controller"
	KindEndpoint   LinkKind = "endpoint"
	KindService    LinkKind = "service"
	KindClient     LinkKind = "client"
	KindEnv        LinkKind = "env"
)

// Link — строка списка (№8, №11). Causes — id корня правки или строк-таблиц, от которых строка
// зависит; Owner — строка-таблица, которой принадлежит колонка (№23). breaks — связующие колонки
// строки-таблицы и их цели: Unlink разрывает те, чья цель удаляется. renames — слои колонки, которые
// переименовывает Rename. UsedBy — кто использует Dto файла, кроме того, что удаляется вместе с ним (№26).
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
	UsedBy  []string
	Service string
	// client — узел клиента, который следует за правкой сам: выбор решает только его имя
	client  bool
	breaks  []columnTarget
	renames []layerRename
}

// layerRename — переименование слоя колонки: kind — OpRenameColumn или OpRenameDraft.
type layerRename struct {
	kind     LinkOpKind
	from, to string
}

type columnTarget struct{ column, target uuid.UUID }

// LinkList — список связанных сущностей правки корня Root и предупреждения: о смене типа PK,
// Endpoints — у кого Request или Response станет пустым (№20), Manual — чей рукописный код может не
// собраться: endpoint и Dto (№45, №51), External — что изменится или удалится в других сервисах (№7, №8).
type LinkList struct {
	Root      uuid.UUID
	Links     []Link
	Warning   PkWarning
	Endpoints []LinkNote
	Manual    []LinkNote
	External  []LinkNote
}

// LinkNote — пункт предупреждения. Causes — как у Link: пункт относится к правке, если сработал
// корень или одна из строк (выбрано Delete или Rename).
type LinkNote struct {
	Id      uuid.UUID
	Kind    LinkKind
	Text    string
	Causes  []uuid.UUID
	Service string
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
	OpUnlinkTable  LinkOpKind = "unlink_table"
	OpRenameColumn LinkOpKind = "rename_column"
	OpRenameDraft  LinkOpKind = "rename_draft"
	OpRenameTable  LinkOpKind = "rename_table"
	OpRenamePk     LinkOpKind = "rename_pk"
	OpUnlinkField  LinkOpKind = "unlink_field"
	OpDeleteField  LinkOpKind = "delete_field"
	OpDeleteFile   LinkOpKind = "delete_file"

	OpRenameFile       LinkOpKind = "rename_file"
	OpRenameDto        LinkOpKind = "rename_dto"
	OpRenameController LinkOpKind = "rename_controller"
	OpRenameClient     LinkOpKind = "rename_client"
	OpRenameEnv        LinkOpKind = "rename_env"

	// OpKeepName — узел клиента следует за источником под прежним именем
	OpKeepName LinkOpKind = "keep_name"
)

// renameOps — переименование строк, кроме колонок: у тех имена слоёв разные (Link.renames).
var renameOps = map[LinkKind]LinkOpKind{
	KindTable: OpRenameTable, KindFile: OpRenameFile, KindDto: OpRenameDto, KindController: OpRenameController,
	KindClient: OpRenameClient, KindEnv: OpRenameEnv,
}

// LinkOp — действие Kind над записью Id (OpRenameDraft — над черновиком колонки); Name — новое имя при переименовании.
type LinkOp struct {
	Kind LinkOpKind
	Id   uuid.UUID
	Name string
}

// DeleteTableLinks — список при удалении таблицы root (№1, №2, №22, №23): обычные FK на неё —
// строки-колонки (Unlink), связки — строки-таблицы (Unlink) со своими ссылками. Ссылки самой
// root не входят. Обход в ширину от root: каждая таблица раскрывается один раз, повторные пути
// только добавляют причины.
func DeleteTableLinks(g LinkGraph, root uuid.UUID) LinkList {
	rows := &linkRows{byId: map[uuid.UUID]*Link{}, order: map[uuid.UUID][2]int{}}
	expanded := map[uuid.UUID]bool{root: true}
	for queue := []uuid.UUID{root}; len(queue) > 0; queue = queue[1:] {
		target := queue[0]
		for ci, c := range g.Columns {
			if !c.refersTo(target) || c.Table == root {
				continue
			}
			table, ti := g.table(c.Table)
			if !c.Link || !table.M2m {
				rows.add(c.Id, [2]int{ti, ci}, target, columnLink(g.serviceOf(table), table, c))
				continue
			}
			l := rows.add(c.Table, [2]int{ti, -1}, target, Link{
				Service: g.Service, Text: table.Name, M2m: true, Draft: table.Draft, Kind: KindTable,
				Actions: []LinkAction{ActionUnlink, ActionDelete}, Default: ActionUnlink,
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

// columnLink — строка-колонка: Unlink по умолчанию; у строки PK — только Unlink (Р5).
func columnLink(service string, table GraphTable, c GraphColumn) Link {
	actions := []LinkAction{ActionUnlink, ActionDelete}
	if c.PkRow {
		actions = actions[:1]
	}

	return Link{
		Service: service, Text: table.Name + "." + c.name(), Draft: c.draft(), Kind: KindColumn,
		Actions: actions, Default: ActionUnlink,
	}
}

// list — строки в стабильном порядке; owners — колонка таблицы, у которой есть строка-таблица,
// получает Owner (только удаление).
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
// бы одна причина (корень — всегда) и не сработал Owner. Сначала до неподвижной точки строки без
// Owner, затем колонки таблиц, у которых есть своя строка.
func (list LinkList) visible(choices map[uuid.UUID]LinkAction) map[uuid.UUID]bool {
	seen := map[uuid.UUID]bool{}
	fired := func(id uuid.UUID) bool { return id == list.Root || fires(seen[id], choices[id]) }
	causeFired := func(l Link) bool { return slices.ContainsFunc(l.Causes, fired) }
	for changed := true; changed; {
		changed = false
		for _, l := range list.Links {
			if l.Owner == uuid.Nil && !seen[l.Id] && causeFired(l) {
				seen[l.Id], changed = true, true
			}
		}
	}
	for _, l := range list.Links {
		if l.Owner != uuid.Nil {
			seen[l.Id] = causeFired(l) && !fired(l.Owner)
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
// колонки, чья цель удаляется (корень или сработавшая строка-таблица), и снять с неё признак m2m.
func (l Link) ops(action LinkAction, root uuid.UUID, visible map[uuid.UUID]bool, chosen map[uuid.UUID]LinkAction) []LinkOp {
	switch {
	case l.client || action == ActionKeep:
		return l.kept(action)
	case action == ActionRename:
		return l.renamed()
	case action == ActionDelete:
		return []LinkOp{{l.deleteOp(), l.Id, ""}}
	case l.Kind == KindTable:
		return l.unlinkTable(func(target uuid.UUID) bool {
			return target == root || fires(visible[target], chosen[target])
		})
	case l.Kind == KindField:
		return []LinkOp{{OpUnlinkField, l.Id, ""}}
	}

	return []LinkOp{{OpUnlinkColumn, l.Id, ""}}
}

// kept — строка, чей узел не трогают; узел клиента при Keep сохраняет имя.
func (l Link) kept(action LinkAction) []LinkOp {
	if l.client && action == ActionKeep {
		return []LinkOp{{OpKeepName, l.Id, ""}}
	}

	return nil
}

// unlinkTable разрывает связующие колонки связки, чья цель удаляется, и снимает признак m2m.
func (l Link) unlinkTable(deleted func(target uuid.UUID) bool) []LinkOp {
	var ops []LinkOp
	for _, b := range l.breaks {
		if deleted(b.target) {
			ops = append(ops, LinkOp{OpUnlinkColumn, b.column, ""})
		}
	}

	return append(ops, LinkOp{OpUnlinkTable, l.Id, ""})
}

// renamed — новое имя узла, чей вид переименовывается целиком, или части составной строки.
func (l Link) renamed() []LinkOp {
	if op := renameOps[l.Kind]; op != "" {
		return []LinkOp{{op, l.Id, l.NewName}}
	}
	var ops []LinkOp
	for _, rename := range l.renames {
		ops = append(ops, LinkOp{rename.kind, l.Id, rename.to})
	}

	return ops
}

// deleteOp — действие, которым удаляют узел строки.
func (l Link) deleteOp() LinkOpKind {
	switch l.Kind {
	case KindTable:
		return OpDeleteTable
	case KindFile:
		return OpDeleteFile
	case KindField:
		return OpDeleteField
	}

	return OpDeleteColumn
}

// ChangesOthers — правка меняет другие сервисы, кроме service.
func (list LinkList) ChangesOthers(service string) bool {
	return len(list.External) > 0 || slices.ContainsFunc(list.Links, func(l Link) bool { return l.Service != service })
}

// Version — хэш списка вместе с предупреждениями: одинаковый список — одинаковый хэш; показывать
// нечего (нет строк и предупреждений) — пустая строка.
func (list LinkList) Version() string {
	if len(list.Links)+len(list.Endpoints)+len(list.Manual)+len(list.External) == 0 && list.Warning == (PkWarning{}) {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%+v", list)

	return hex.EncodeToString(h.Sum(nil))
}
