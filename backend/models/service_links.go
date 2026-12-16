package models

import (
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
)

// Списки окна при правке сервиса и клиента (№8, №12, №24, №32, №44).

// RenameClientLinks — список при переименовании клиента c в name: папка, пакет и поле clients меняются
// вместе, выбор — только у ключа .env (№44).
func RenameClientLinks(c *Client, name string) (LinkList, error) {
	row, err := c.envLink(name, c.Id())

	return LinkList{Root: c.Id(), Links: []Link{row}}, err
}

// RenameServiceLinks — список при переименовании сервиса s в name: колонки EK снимка g и клиенты clients
// следуют всегда; автоматическое имя клиента и ключ .env — по выбору.
func RenameServiceLinks(g LinkGraph, s *Service, name string, clients []*Client) (LinkList, error) {
	list := LinkList{Root: s.Id()}
	for _, c := range g.Columns {
		if t, _ := g.table(c.Table); t.External && !c.Layers[0].Draft && c.Layers[0].Target != uuid.Nil {
			list.External = append(list.External, columnNote(t, c, s.Id()))
		}
	}
	for _, c := range clients {
		if c.Name() != strcase.ToKebab(s.Name()) {
			list.External = append(list.External, c.note(effectChanged, s.Id()))
			continue
		}
		rows, err := c.renameRows(name, s.Id())
		if err != nil {
			return list, err
		}
		list.Links = append(list.Links, rows...)
	}

	return list, nil
}

// DeleteServiceLinks — список при удалении сервиса root: колонки EK снимка g — как при удалении таблицы
// (№12), клиенты clients удаляются целиком (№8).
func DeleteServiceLinks(g LinkGraph, root uuid.UUID, clients []*Client) LinkList {
	list := LinkList{Root: root}
	for _, c := range g.Columns {
		t, _ := g.table(c.Table)
		if !t.External || !slices.ContainsFunc(c.Layers, func(l GraphLayer) bool { return l.Target != uuid.Nil }) {
			continue
		}
		row := columnLink(t.Service, t, c)
		row.Id, row.Causes = c.Id, []uuid.UUID{root}
		list.Links = append(list.Links, row)
	}
	for _, c := range clients {
		list.External = append(list.External, c.note(effectDeleted, root))
	}

	return list
}

// columnNote — предупреждение: колонка c таблицы t другого сервиса следует за правкой cause.
func columnNote(t GraphTable, c GraphColumn, cause uuid.UUID) LinkNote {
	return LinkNote{
		Service: t.Service, Id: c.Id, Kind: KindColumn, Causes: []uuid.UUID{cause},
		Text: t.Name + "." + c.name() + ": " + effectChanged,
	}
}

func (c *Client) note(effect string, cause uuid.UUID) LinkNote {
	return LinkNote{Service: c.service.Name(), Id: c.Id(), Kind: KindClient, Text: c.Name() + ": " + effect, Causes: []uuid.UUID{cause}}
}

// renameRows — строка клиента с автоматическим именем и зависящая от неё строка ключа .env. Имя, которое
// клиенту не подходит, — только Keep.
func (c *Client) renameRows(name string, cause uuid.UUID) ([]Link, error) {
	free, err := noFieldErrors(c.checkName(name))
	if err != nil {
		return nil, err
	}
	row := c.link(KindClient, c.Id(), c.Name(), name, free, cause)
	if !free {
		return []Link{row}, nil
	}
	env, err := c.envLink(name, c.Id())

	return []Link{row, env}, err
}

// envLink — строка ключа .env клиента, которого переименовывают в name. Ключ уже такой или занят другим
// клиентом или посторонней строкой — только Keep.
func (c *Client) envLink(name string, cause uuid.UUID) (Link, error) {
	key := EnvKeyOf(name)
	if key == c.EnvKey() {
		return c.link(KindEnv, c.envLinkId(), envLine(key), "", false, cause), nil
	}
	free, err := noFieldErrors(c.service.CheckNewEnvKey(name))

	return c.link(KindEnv, c.envLinkId(), envLine(c.EnvKey()), envLine(key), free, cause), err
}

// envSuffix — окончание ключа .env с адресом клиента.
const envSuffix = "_URL"

func envLine(key string) string { return key + envSuffix }

// envLinkId — id строки ключа .env: самой строки в файлах может и не быть.
func (c *Client) envLinkId() uuid.UUID { return uuid.NewSHA1(c.Id(), []byte(clientEnv)) }

// link — строка клиента: free — новое имя можно выбрать.
func (c *Client) link(kind LinkKind, id uuid.UUID, text, newName string, free bool, cause uuid.UUID) Link {
	row := Link{
		Service: c.service.Name(), Id: id, Kind: kind, Text: text, NewName: newName, Causes: []uuid.UUID{cause},
		Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename,
	}
	if !free {
		row.Actions, row.Default = []LinkAction{ActionKeep}, ActionKeep
	}

	return row
}

// noFieldErrors — проверка err прошла; ошибка, которая не о значениях, возвращается.
func noFieldErrors(err error) (bool, error) {
	var errs FieldErrors
	if errors.As(err, &errs) {
		return false, nil
	}

	return err == nil, err
}

// RenamedBy — имя и ключ .env клиента по выбору ops: нет строки или выбрано Keep — прежние.
func (c *Client) RenamedBy(ops []LinkOp) (name, key string) {
	name, key = c.Name(), c.EnvKey()
	for _, op := range ops {
		switch {
		case op.Kind == OpRenameClient && op.Id == c.Id():
			name = op.Name
		case op.Kind == OpRenameEnv && op.Id == c.envLinkId():
			key = strings.TrimSuffix(op.Name, envSuffix)
		}
	}

	return name, key
}

// FollowServiceName переводит ссылки EK сервиса на сервис from в новое имя to; false — таких нет.
func (s *Service) FollowServiceName(from, to string) (bool, error) {
	entities, err := s.Entities()
	if err != nil {
		return false, err
	}
	changed := false
	err = eachRef(entities, (*Attribute).EkTable, func(a *Attribute) error {
		if a.ek().Service != from {
			return nil
		}
		changed = true
		return a.node.SetValues(map[string]string{attrEkService: to})
	})

	return changed, err
}
