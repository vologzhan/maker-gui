package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/sql"
)

// confirmType — ошибка черновика смены типа PK, который записался бы сам, но у правки есть список (Р1).
const confirmType = "Linked columns need confirmation: switch the type back, then choose it again."

// PkLinks — список правки PK, его имя в ней и итоговый тип.
type PkLinks struct {
	List   models.LinkList
	Name   models.PkRename
	PkType string
}

// UpdateAttribute — PUT колонки id (TASK п. 3, №15, №20): правка строки PK со списком связанных
// сущностей, остальные колонки — как PutAttribute. Не nil-список — ничего не записано и черновик
// не менялся. Ошибки значений самой колонки — черновик без списка.
func (r *Repository) UpdateAttribute(id uuid.UUID, v models.AttributeValues, req LinkRequest) (models.FieldErrors, *PkLinks, error) {
	parentId, err := r.attributeParent(uuid.Nil, id, PutUpdate)
	if err != nil {
		return nil, nil, err
	}
	asked := v.NameDb
	v = r.attributeValues(parentId, id, v)
	// v уже с ролями и итоговым именем: PutAttribute снова вывел бы имя PK из типа
	put := func() (models.FieldErrors, error) { return put(r, r.attributeKind(), parentId, id, v, PutUpdate) }
	g, links, err := r.pkEditLinks(parentId, id, asked, v)
	if err != nil || links.List.Version() == "" {
		if err != nil {
			return nil, nil, err
		}
		errs, err := put()
		return errs, nil, err
	}
	ops, ok := models.Resolve(links.List, req.Choices)
	if req.Version != links.List.Version() || !ok {
		return nil, &links, nil
	}
	if _, written := r.attributes[id]; !written {
		r.renameDrafts(g, ops)
		v.NameDb = links.Name.NameBy(ops)
		errs, err := put()
		return errs, nil, err
	}

	return nil, nil, confirmedPut(r, &r.attrDrafts, confirmedLinks{id, links.List.Version(), req.Choices}, put)
}

// pkEditLinks — список правки строки PK id таблицы parentId значениями v; asked — имя, заданное в
// правке. Пуст, если это не строка PK (записанная или незаписанной таблицы) или у значений есть ошибки.
func (r *Repository) pkEditLinks(parentId, id uuid.UUID, asked string, v models.AttributeValues) (models.LinkGraph, PkLinks, error) {
	a, written := r.attributes[id]
	_, tableWritten := r.entities[parentId]
	if !v.PkRow || tableWritten && !written {
		return models.LinkGraph{}, PkLinks{}, nil
	}
	errs, err := r.AttributeErrors(parentId, id, v)
	if err != nil || len(errs.WithoutUnsaved()) > 0 {
		return models.LinkGraph{}, PkLinks{}, err
	}
	g, err := r.linkGraph(r.parentOf(parentId))
	if err != nil {
		return models.LinkGraph{}, PkLinks{}, err
	}
	links := PkLinks{Name: models.PkRename{Id: id, From: asked, To: v.NameDb, Draft: !written}, PkType: v.Type.Name}
	// тип меняет эта правка, а не прежняя в той же миграции (UX §3)
	var warning models.PkWarning
	if written {
		prev := a.Values()
		links.Name.To = models.PkNameAfter(prev.NameDb, prev.Type, v.Type, v.NameDb, func(name string) bool {
			return a.Entity().CheckAttributeNameFree(name, id) == nil
		})
		if v.Type.Name != prev.Type.Name {
			if warning, err = r.pkWarning(a.Entity(), links.Name.To, v); err != nil {
				return models.LinkGraph{}, PkLinks{}, err
			}
		}
	}
	links.List = models.PkEditLinks(g, parentId, links.Name, warning)

	return g, links, nil
}

// pkWarning — предупреждение о смене типа PK таблицы e (№15, №24, Р6): миграция от базы текущей
// миграции (её нет — нынешней схемы) к схеме после правки ключа.
func (r *Repository) pkWarning(e *models.Entity, name string, v models.AttributeValues) (models.PkWarning, error) {
	s := e.Service()
	cur, err := s.Schema()
	if err != nil {
		return models.PkWarning{}, err
	}
	base := cur
	if m, ok := r.migrations[s.Id()]; ok {
		base = m.base
	}
	after := sql.WithKey(cur, e.Id(), name, v.Type.Db(true), v.Type.Db(false))
	n, notNull := sql.RecreatedRefs(base, after, e.Id())

	return models.PkWarning{Recreated: n, NotNull: notNull}, nil
}

// updateAttribute изменяет записанную колонку attr таблицы e; у строки PK — с автоименами ссылок
// по выбору из put (Р1) в той же правке таблиц, затем черновики.
func (r *Repository) updateAttribute(e *models.Entity, attr *models.Attribute, v models.AttributeValues) error {
	g, links, err := r.pkEditLinks(e.Id(), attr.Id(), v.NameDb, v)
	if err != nil {
		return err
	}
	ops, ok := r.confirmedOps(attr.Id(), links.List)
	if !ok {
		if v.Type.Name != attr.Values().Type.Name {
			return models.FieldErrors{{Name: "type", Message: confirmType}}
		}
		return models.FieldErrors{{Name: "name_db", Message: confirmLinked}}
	}
	if links.List.Version() != "" {
		v.NameDb = links.Name.NameBy(ops)
	}
	err = r.ChangeTables(e.Service(), func() error {
		if err := e.ResolveFk(&v); err != nil {
			return err
		}
		if err := r.renameWritten(ops); err != nil {
			return err
		}
		return attr.Update(v)
	})
	if err == nil {
		r.renameDrafts(g, ops)
	}

	return err
}
