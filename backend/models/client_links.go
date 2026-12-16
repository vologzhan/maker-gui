package models

import (
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// Follower — клиент другого сервиса, который следует за источником; State связано со снимком источника.
type Follower struct {
	Client *Client
	State  ClientState
}

// Что станет с узлом клиента — окончание предупреждения external.
const (
	effectChanged = "changed"
	effectDeleted = "deleted"
	// effectByChoice — поле на удаляемый Dto: Unlink в его строке меняет тип, Delete удаляет поле
	effectByChoice = "changed or deleted"
)

// FollowLinks дополняет список правки источника src клиентами: автоматическое имя узла клиента — строка
// Rename/Keep, остальное, что изменится или удалится, — предупреждения external. Причина — корень (root —
// его правка) или строка списка, от выбора в которой зависит изменение. Ошибка — клиента нельзя
// привести к правке.
func FollowLinks(g ApiGraph, list LinkList, src SourceApi, root SourceEdit, clients []Follower) (LinkList, error) {
	base := src.with(root)
	rows := g.rowEdits(list)
	p := followPlan{list: &list, chosen: list.chosenFields()}
	for _, c := range clients {
		p.client = c.Client
		now, busy, err := c.follow(src, base)
		if err != nil {
			return list, err
		}
		p.compare(c.State, now, busy, list.Root)
		for _, row := range rows {
			next, busy, err := c.follow(src, base.with(row.edit))
			if err != nil {
				return list, err
			}
			p.compare(now, next, busy, row.cause)
		}
	}

	return list, nil
}

// follow — состояние клиента после правки источника и имена, которые в нём заняты.
func (f Follower) follow(before, after SourceApi) (ClientState, map[uuid.UUID]string, error) {
	st, busy := followSource(before, after, f.State, nil)
	err := f.Client.CheckState(st)
	var errs FieldErrors
	if errors.As(err, &errs) {
		err = FieldErr("", "client '%s' of service '%s': %s", f.Client.Name(), f.Client.Service().Name(), errs.Error())
	}

	return st, busy, err
}

// rowEdit — что меняет в источнике выбор Rename или Delete в строке cause.
type rowEdit struct {
	cause uuid.UUID
	edit  SourceEdit
}

func (g ApiGraph) rowEdits(list LinkList) []rowEdit {
	var out []rowEdit
	for _, l := range list.Links {
		switch {
		case l.Kind == KindFile && slices.Contains(l.Actions, ActionDelete):
			var dtos []uuid.UUID
			for id := range g.dtosOf(l.Id) {
				dtos = append(dtos, id)
			}
			out = append(out, rowEdit{l.Id, DeleteFromSource(dtos...)})
		case !slices.Contains(l.Actions, ActionRename):
		case l.Kind == KindController:
			out = append(out, rowEdit{l.Id, renameSourceController(l.Id, l.NewName)})
		case l.Kind == KindDto:
			out = append(out, rowEdit{l.Id, RenameSourceDto(l.Id, l.NewName)})
		}
	}

	return out
}

// chosenFields — поля источника, у которых в списке есть выбор Unlink или Delete.
func (list LinkList) chosenFields() idSet {
	out := idSet{}
	for _, l := range list.Links {
		if l.Kind == KindField {
			out[l.Id] = true
		}
	}

	return out
}

// followPlan переводит отличия двух состояний клиента client в строки и предупреждения списка.
type followPlan struct {
	list   *LinkList
	client *Client
	chosen idSet
}

// compare добавляет то, чем now отличается от was; busy — новые имена, занятые в клиенте.
func (p *followPlan) compare(was, now ClientState, busy map[uuid.UUID]string, cause uuid.UUID) {
	c := nodeCompare{p, busy, cause}
	for _, m := range was.Methods {
		next := findId(now.Methods, m.Id, methodId)
		if next == nil {
			c.note(m.Id, KindEndpoint, m.Name, effectDeleted)
			continue
		}
		c.node(m.Id, KindEndpoint, m.Name, m.Name, next.Name, !m.sameCall(*next), m.Ref != next.Ref)
	}
	for _, d := range was.Dtos {
		next := findId(now.Dtos, d.Id, clientDtoId)
		text := string(d.Section) + " / " + d.Name
		if next == nil {
			c.note(d.Id, KindDto, text, effectDeleted)
			continue
		}
		c.node(d.Id, KindDto, text, d.Name, next.Name, next.hasNewFields(d), d.Ref != next.Ref)
		c.fields(d, *next, text)
	}
}

// hasNewFields — в Dto есть поля, которых нет в was.
func (d ClientDto) hasNewFields(was ClientDto) bool {
	return slices.ContainsFunc(d.Fields, func(f ClientField) bool { return findId(was.Fields, f.Id, clientFieldId) == nil })
}

// nodeCompare — compare одной причины cause.
type nodeCompare struct {
	*followPlan
	busy  map[uuid.UUID]string
	cause uuid.UUID
}

func (c nodeCompare) fields(was, now ClientDto, dto string) {
	for _, f := range was.Fields {
		next, text := findId(now.Fields, f.Id, clientFieldId), dto+" / "+f.Name
		switch {
		case next == nil:
			c.note(f.Id, KindField, text, effectDeleted)
		case c.chosen[f.Source] && f.Type != next.Type:
			c.note(f.Id, KindField, text, effectByChoice)
		default:
			renamed := *next
			renamed.Ref = f.Ref
			c.node(f.Id, KindField, text, f.Name, next.Name, !f.sameWire(renamed), f.Ref != next.Ref)
		}
	}
}

// node — узел остался: новое имя — строка; предупреждение — если изменилось содержимое или одна только
// ссылка на источник, о которой иначе не сказано.
func (c nodeCompare) node(id uuid.UUID, kind LinkKind, text, from, to string, changed, ref bool) {
	if from != to {
		c.rename(id, kind, text, to)
	}
	if changed || ref && from == to {
		c.note(id, kind, text, effectChanged)
	}
}

func (c nodeCompare) rename(id uuid.UUID, kind LinkKind, text, to string) {
	row := Link{
		Service: c.client.Service().Name(), Id: id, Text: c.text(text), NewName: to, Kind: kind, Causes: []uuid.UUID{c.cause},
		Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename, client: true,
	}
	if name, ok := c.busy[id]; ok {
		row.NewName, row.Actions, row.Default = name, []LinkAction{ActionKeep}, ActionKeep
	}
	c.list.Links = append(c.list.Links, row)
}

func (c nodeCompare) note(id uuid.UUID, kind LinkKind, text, effect string) {
	note := LinkNote{Service: c.client.Service().Name(), Id: id, Kind: kind, Text: fmt.Sprintf("%s: %s", c.text(text), effect)}
	same := func(n LinkNote) bool { return n.Id == id && n.Text == note.Text }
	i := slices.IndexFunc(c.list.External, same)
	if i < 0 {
		i, c.list.External = len(c.list.External), append(c.list.External, note)
	}
	if known := &c.list.External[i]; !slices.Contains(known.Causes, c.cause) {
		known.Causes = append(known.Causes, c.cause)
	}
}

func (p *followPlan) text(node string) string { return p.client.Name() + " / " + node }

// HasClients — правка меняет клиентов других сервисов.
func (list LinkList) HasClients() bool {
	return len(list.External) > 0 || slices.ContainsFunc(list.Links, func(l Link) bool { return l.client })
}

// KeptNames — узлы клиентов, чьё имя по выбору ops остаётся прежним.
func KeptNames(ops []LinkOp) []uuid.UUID {
	var out []uuid.UUID
	for _, op := range ops {
		if op.Kind == OpKeepName {
			out = append(out, op.Id)
		}
	}

	return out
}
