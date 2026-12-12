package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/sql"
)

// confirmType — ошибка черновика смены типа PK, который записался бы сам, но у правки есть список (Р1).
const confirmType = "Linked columns need confirmation: switch the type back, then choose it again."

// PkLinks — список правки PK и итоговые имя и тип PK.
type PkLinks struct {
	List   models.LinkList
	PkName string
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
	if v, err = r.attributeValues(parentId, id, v); err != nil {
		return nil, nil, err
	}
	put := func() (models.FieldErrors, error) { return r.PutAttribute(parentId, id, v, PutUpdate) }
	links, g, err := PkLinks{}, models.LinkGraph{}, error(nil)
	if v.PkRow && !v.PrimaryKey {
		g, links.List, err = r.disablePkList(parentId, id, v)
	} else {
		g, links, err = r.pkEditLinks(parentId, id, v)
	}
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
		errs, err := put()
		return errs, nil, err
	}

	return nil, nil, confirmedPut(r, &r.attrDrafts, confirmedLinks{id, links.List.Version(), req.Choices}, put)
}

// pkEditLinks — список правки строки PK id таблицы parentId значениями v. Пуст, если это не
// включённая строка PK (записанная или незаписанной таблицы) или у значений есть ошибки.
func (r *Repository) pkEditLinks(parentId, id uuid.UUID, v models.AttributeValues) (models.LinkGraph, PkLinks, error) {
	a, written := r.attributes[id]
	_, tableWritten := r.entities[parentId]
	if !v.PkRow || !v.PrimaryKey || tableWritten && !written {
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
	links := PkLinks{PkName: v.NameDb, PkType: v.Type.Name}
	// тип меняет эта правка, а не прежняя в той же миграции (UX §3)
	var warning models.PkWarning
	if written {
		prev := a.Values()
		links.PkName = models.PkNameAfter(prev.NameDb, prev.Type, v.Type, v.NameDb, func(name string) bool {
			return a.Entity().CheckAttributeNameFree(name, id) == nil
		})
		if v.Type.Name != prev.Type.Name {
			if warning, err = r.pkWarning(a.Entity(), links.PkName, v); err != nil {
				return models.LinkGraph{}, PkLinks{}, err
			}
		}
	}
	links.List = models.PkEditLinks(g, parentId, links.PkName, warning)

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
	g, links, err := r.pkEditLinks(e.Id(), attr.Id(), v)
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

// confirmDisable — ошибка черновика выключения PK, который записался бы сам, но есть ссылки (Р1).
const confirmDisable = "Linked columns need confirmation: enable PK, then disable it again."

// disablePkList — список выключения PK id связки parentId (TASK п. 5, №13, Р3). Пуст, если строка
// PK не записана, у значений есть ошибки или связующие колонки не на месте (тогда — ошибка поля
// primary_key у черновика, без списка).
func (r *Repository) disablePkList(parentId, id uuid.UUID, v models.AttributeValues) (models.LinkGraph, models.LinkList, error) {
	a, written := r.attributes[id]
	if !written || !a.Entity().M2m() || a.Entity().CheckDisablePk() != nil {
		return models.LinkGraph{}, models.LinkList{}, nil
	}
	errs, err := r.AttributeErrors(parentId, id, v)
	if err != nil || len(errs.WithoutUnsaved()) > 0 {
		return models.LinkGraph{}, models.LinkList{}, err
	}
	g, err := r.linkGraph(r.parentOf(parentId))
	if err != nil {
		return models.LinkGraph{}, models.LinkList{}, err
	}

	return g, models.DisablePkLinks(g, parentId), nil
}

// disablePk выключает PK pk связки e: проверка пары до первой мутации, ссылки на связку — по
// выбору из put (Р1), разрыв и удаление ссылок и выключение — одной правкой таблиц (№20).
func (r *Repository) disablePk(e *models.Entity, pk *models.Attribute) error {
	if err := e.CheckDisablePk(); err != nil {
		return err
	}
	s := e.Service()
	g, err := r.linkGraph(s.Id())
	if err != nil {
		return err
	}
	ops, ok := r.confirmedOps(pk.Id(), models.DisablePkLinks(g, e.Id()))
	if !ok {
		return models.FieldErrors{{Name: "primary_key", Message: confirmDisable}}
	}
	p, err := r.deletePlan(s.Id(), e.Id(), g, ops, false)
	if err != nil {
		return err
	}
	err = r.ChangeTables(s, func() error {
		if p.written() {
			if err := r.deleteWritten(s, p); err != nil {
				return err
			}
		}
		return e.DisablePk(pk)
	})
	if err == nil {
		r.afterDelete(p)
	}

	return err
}
