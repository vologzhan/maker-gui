package models

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
)

// RenameTableLinks — список при переименовании таблицы root в newName (№3, №4, №14, №19, №21):
// FK-колонки на неё с именем таблицы в имени, в том числе её ссылки на себя, и связки с автоименем; под
// связкой — такие же ссылки на неё, на всю глубину. По умолчанию Rename; остальные имена не входят, но
// о колонках EK других сервисов, у которых меняется только ссылка, — предупреждения External.
func RenameTableLinks(g LinkGraph, root uuid.UUID, newName string) LinkList {
	r := newRenamer(g)
	r.tableNames[root] = newName
	for queue := []uuid.UUID{root}; len(queue) > 0; queue = queue[1:] {
		target, _ := g.table(queue[0])
		r.renameColumns(target, target.PkName)
		queue = append(queue, r.renameLinkTables(root, target)...)
	}

	return r.list(root)
}

// PkEditLinks — список при правке PK таблицы root: ссылки с именем PK в окончании по новому имени newPk
// (итоговое имя — PkNameAfter) и предупреждение о смене типа warning (№15, №24). Имя PK меняется вслед
// за типом — первой идёт строка самого PK, остальные зависят от неё: PK оставляет имя — их нет. Тип
// колонок EK меняется при любом выборе, поэтому о смене типа — предупреждение у каждой.
func PkEditLinks(g LinkGraph, root uuid.UUID, pk PkRename, warning PkWarning) LinkList {
	r := newRenamer(g)
	target, _ := g.table(root)
	if pk.Type != target.PkType {
		for _, c := range g.Columns {
			r.noteExternal(c, root)
		}
	}
	r.renameColumns(target, pk.To)
	list := r.list(root)
	list.Warning = warning
	if pk.From == pk.To {
		return list
	}
	for i := range list.Links {
		list.Links[i].Causes = []uuid.UUID{pk.Id}
	}
	list.Links = slices.Insert(list.Links, 0, Link{
		Service: g.Service, Id: pk.Id, Text: target.Name + "." + pk.From, NewName: pk.To, Draft: pk.Draft, Kind: KindColumn,
		Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename, Causes: []uuid.UUID{root},
		renames: []layerRename{{kind: OpRenamePk, from: pk.From, to: pk.To}},
	})

	return list
}

// PkRename — имя строки PK Id в правке: From — заданное в ней, To — итоговое (PkNameAfter), и её тип
// после правки Type.
type PkRename struct {
	Id       uuid.UUID
	From, To string
	Type     string
	Draft    bool
}

// NameBy — имя строки PK по выбору ops: без переименования — From.
func (pk PkRename) NameBy(ops []LinkOp) string {
	if slices.ContainsFunc(ops, func(op LinkOp) bool { return op.Kind == OpRenamePk && op.Id == pk.Id }) {
		return pk.To
	}

	return pk.From
}

// renamer — строки списка переименований и имена, уже выданные строкам: они заняты для следующих.
type renamer struct {
	g          LinkGraph
	rows       *linkRows
	tableNames map[uuid.UUID]string
	columns    map[uuid.UUID][]Named
	external   []LinkNote
}

// list — строки и предупреждения правки корня root.
func (r *renamer) list(root uuid.UUID) LinkList {
	out := r.rows.list(root, r.g, false)
	out.External = r.external

	return out
}

// noteExternal — предупреждение: записанная колонка c другого сервиса следует за своей целью target.
func (r *renamer) noteExternal(c GraphColumn, target uuid.UUID) {
	table, _ := r.g.table(c.Table)
	noted := slices.ContainsFunc(r.external, func(n LinkNote) bool { return n.Id == c.Id })
	if !table.External || noted || !c.writtenRef(target) {
		return
	}
	r.external = append(r.external, columnNote(table, c, target))
}

func newRenamer(g LinkGraph) *renamer {
	return &renamer{
		g:          g,
		rows:       &linkRows{byId: map[uuid.UUID]*Link{}, order: map[uuid.UUID][2]int{}},
		tableNames: map[uuid.UUID]string{},
		columns:    map[uuid.UUID][]Named{},
	}
}

// newTableName — имя таблицы после правки: новое, если её переименовывают, иначе прежнее.
func (r *renamer) newTableName(t GraphTable) string {
	if name, ok := r.tableNames[t.Id]; ok {
		return name
	}

	return t.Name
}

// renameColumns — строки колонок, ссылающихся на target, в чьём имени есть меняющаяся часть — имя
// таблицы или PK (newPk); новое имя равно старому или длиннее maxDbName — строки нет. Слои колонки проверяются порознь:
// имя слоя — по цели этого же слоя; в строке — первый переименованный. Записанное имя колонки EK не
// меняется — вместо строки предупреждение.
func (r *renamer) renameColumns(target GraphTable, newPk string) {
	from := FkParts{Table: target.Name, Pk: target.PkName}
	to := FkParts{Table: r.newTableName(target), Pk: newPk}
	for ci, c := range r.g.Columns {
		if !c.refersTo(target.Id) || r.rows.addCause(c.Id, target.Id) {
			continue
		}
		renames := r.layerRenames(c, target.Id, from, to)
		written := slices.ContainsFunc(renames, func(l layerRename) bool { return l.kind == OpRenameColumn })
		if from != to && !written {
			r.noteExternal(c, target.Id)
		}
		if len(renames) == 0 {
			continue
		}
		for _, rename := range renames {
			r.columns[c.Table] = append(r.columns[c.Table], Named{Id: c.Id, Name: rename.to})
		}
		table, ti := r.g.table(c.Table)
		r.rows.add(c.Id, [2]int{ti, ci}, target.Id, Link{
			Service: r.g.serviceOf(table), Text: table.Name + "." + renames[0].from, NewName: renames[0].to, Draft: c.draft(), Kind: KindColumn,
			Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename, renames: renames,
		})
	}
}

// layerRenames — переименования слоёв колонки c, которые ссылаются на target; номер
// сохраняется, занятое имя — следующий свободный номер.
func (r *renamer) layerRenames(c GraphColumn, target uuid.UUID, from, to FkParts) []layerRename {
	var out []layerRename
	for _, l := range c.Layers {
		if l.Target != target {
			continue
		}
		base, suffix, ok := RenamedFkName(l.Name, from, to, c.Link)
		if !ok {
			continue
		}
		taken := r.takenColumns(c)
		name := base + suffix
		if FreeName(name, taken, goName) != name {
			name = FreeName(base, taken, goName)
		}
		if name == l.Name || len(name) > maxDbName {
			continue
		}
		kind := OpRenameColumn
		if l.Draft {
			kind = OpRenameDraft
		}
		out = append(out, layerRename{kind: kind, from: l.Name, to: name})
	}

	return out
}

// takenColumns — имена, занятые для нового имени колонки c: другие колонки её таблицы, имена
// Reserved и имена, выданные строкам этого списка.
func (r *renamer) takenColumns(c GraphColumn) []Named {
	table, _ := r.g.table(c.Table)
	var taken []Named
	for _, other := range r.g.Columns {
		if other.Table == c.Table && other.Id != c.Id {
			for _, l := range other.Layers {
				taken = append(taken, Named{Id: other.Id, Name: l.Name})
			}
		}
	}
	for _, name := range table.Reserved {
		taken = append(taken, Named{Name: name})
	}

	return append(taken, r.columns[c.Table]...)
}

// renameLinkTables — строки связок с автоименем, у которых связующая колонка ссылается на target;
// возвращает связки, раскрываемые впервые (каждая — один раз). Имя связки следует за колонкой того же
// слоя: записанную связку не меняет ссылка только из черновика (цель не записана).
func (r *renamer) renameLinkTables(root uuid.UUID, target GraphTable) []uuid.UUID {
	var next []uuid.UUID
	for _, c := range r.g.Columns {
		link, ti := r.g.table(c.Table)
		refers := slices.ContainsFunc(c.Layers, func(l GraphLayer) bool { return l.Target == target.Id && l.Draft == link.Draft })
		if !c.Link || c.Table == root || !refers || r.rows.addCause(c.Table, target.Id) {
			continue
		}
		name, ok := r.linkTableName(link, target)
		if !ok || name == link.Name || len(name) > maxDbName {
			continue
		}
		r.tableNames[link.Id] = name
		r.rows.add(link.Id, [2]int{ti, -1}, target.Id, Link{
			Service: r.g.Service, Text: link.Name, NewName: name, M2m: true, Draft: link.Draft, Kind: KindTable,
			Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename,
		})
		next = append(next, link.Id)
	}

	return next
}

// linkTableName — новое имя связки link с автоименем при переименовании её цели target (Р2);
// занятое — следующий свободный номер. Прежние имена таблиц, которые тоже переименуют, заняты: связки
// переименовываются раньше корня, а у строки могут выбрать Keep. Таблицы других сервисов имён не занимают. false — связка не m2m, пары нет или имя ручное.
func (r *renamer) linkTableName(link GraphTable, target GraphTable) (string, bool) {
	targets, ok := r.linkTargets(link)
	if !link.M2m || !ok {
		return "", false
	}
	stem, suffix, ok := renamedLinkTable(link.Name, targets, target.Name, r.newTableName(target))
	if !ok {
		return "", false
	}
	var taken []Named
	for _, t := range r.g.Tables {
		if t.Id != link.Id && !t.External {
			taken = append(taken, Named{Id: t.Id, Name: t.Name}, Named{Id: t.Id, Name: r.newTableName(t)})
		}
	}
	if name := stem + suffix; FreeName(name, taken, strcase.ToKebab) == name {
		return name, true
	}

	return FreeName(stem, taken, strcase.ToKebab), true
}

// linkTargets — прежние имена целей связующих колонок связки в порядке колонок; false — их не две.
func (r *renamer) linkTargets(link GraphTable) ([LinkSlots]string, bool) {
	var names []string
	for _, c := range r.g.Columns {
		l := slices.IndexFunc(c.Layers, func(l GraphLayer) bool { return l.Target != uuid.Nil })
		if c.Table != link.Id || !c.Link || l < 0 {
			continue
		}
		t, i := r.g.table(c.Layers[l].Target)
		if i < 0 {
			return [LinkSlots]string{}, false
		}
		names = append(names, t.Name)
	}
	if len(names) != LinkSlots {
		return [LinkSlots]string{}, false
	}

	return [LinkSlots]string{names[0], names[1]}, true
}
