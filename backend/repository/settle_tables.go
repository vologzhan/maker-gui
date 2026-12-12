package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

// Таблицы и колонки через put/settle (FAQ 6, 7, 15): писатели выполняются внутри ChangeTables
// (миграция, FK, связи); модельные проверки — до мутации, их ошибки — ошибки полей (WriteErrors).

func (r *Repository) entityKind() draftKind[models.EntityValues] {
	return draftKind[models.EntityValues]{
		store:    &r.entityDrafts,
		errorsOf: r.EntityErrors,
		ready:    func(d *Draft[models.EntityValues]) bool { return r.isService(d.ParentId) },
		write:    r.writeEntity,
	}
}

func (r *Repository) entityExists(id uuid.UUID) bool {
	_, ok := r.entities[id]
	return ok || r.entityDrafts.has(id)
}

// PutEntity сохраняет таблицу id; при создании родитель — сервис или черновик сервиса serviceId.
// Цели связки (LinkTables) задаются только при создании, m2m незаписанной таблицы — по ним;
// после Unlink незаписанной связки (Р4) признак и пара черновика переживают правку имени.
func (r *Repository) PutEntity(serviceId, id uuid.UUID, v models.EntityValues, how Put) (models.FieldErrors, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		e, ok := r.entities[id]
		if !ok {
			return uuid.Nil, false
		}
		return e.Service().Id(), true
	}
	serviceId, err := nodeParent(how, id, serviceId, written, &r.entityDrafts, r.serviceExists, "entity")
	if err != nil {
		return nil, err
	}
	errs, err := put(r, r.entityKind(), serviceId, id, r.entityValues(id, v), how)
	if err == nil {
		r.ensurePkDraft(id)
	}

	return errs, err
}

// entityValues — значения правки таблицы id: у записанной цели связки не задаются; у незаписанной
// признак m2m, цели и пара — из черновика (после Unlink, Р4, — пара), при создании m2m — по целям.
func (r *Repository) entityValues(id uuid.UUID, v models.EntityValues) models.EntityValues {
	if _, ok := r.entities[id]; ok {
		v.LinkTables = nil
	} else if d := r.entityDrafts.find(id); d != nil {
		v.LinkTables, v.M2m, v.LinkColumns = d.Values.LinkTables, d.Values.M2m, d.Values.LinkColumns
	} else {
		v.M2m, v.LinkColumns = len(v.LinkTables) > 0, nil
	}

	return v
}

// ensurePkDraft — у незаписанной таблицы id сразу есть строка PK, как у записанной.
func (r *Repository) ensurePkDraft(id uuid.UUID) {
	if _, written := r.entities[id]; written || !r.entityDrafts.has(id) || r.pkDraft(id) != nil {
		return
	}
	r.attrDrafts.save(uuid.New(), id, models.NewPkValues())
}

// pkDraft — черновик строки PK таблицы entityId; nil — его нет.
func (r *Repository) pkDraft(entityId uuid.UUID) *Draft[models.AttributeValues] {
	for _, d := range r.attrDrafts.children(entityId) {
		if d.Values.PkRow {
			return d
		}
	}
	return nil
}

// newTablePk — id и значения строки PK создаваемой таблицы. Черновик PK с ошибками или выключенный
// (PK связки) остаётся поверх строки PK по умолчанию: settled = false.
func (r *Repository) newTablePk(entityId uuid.UUID) (id uuid.UUID, v models.AttributeValues, settled bool, err error) {
	d := r.pkDraft(entityId)
	if d == nil {
		return uuid.New(), models.NewPkValues(), false, nil
	}
	errs, err := r.AttributeErrors(entityId, d.Id, d.Values)
	if err != nil {
		return uuid.Nil, models.AttributeValues{}, false, err
	}
	if len(errs) > 0 || !d.Values.PrimaryKey {
		return d.Id, models.NewPkValues(), false, nil
	}

	return d.Id, d.Values, true, nil
}

// writeEntity создаёт таблицу с id черновика (со строкой PK и связующими колонками) или изменяет
// записанную: сначала связка (её проверки до мутации), затем имя. Ссылки черновиков на
// созданную таблицу по id переводятся в её имя.
func (r *Repository) writeEntity(d *Draft[models.EntityValues]) error {
	s, err := r.Service(d.ParentId)
	if err != nil {
		return err
	}
	v := d.Values
	if e, ok := r.entities[d.Id]; ok {
		return r.updateEntity(s, e, v)
	}

	pkId, pk, pkSettled, err := r.newTablePk(d.Id)
	if err != nil {
		return err
	}
	var created *models.Entity
	err = r.ChangeTables(s, func() error {
		created, err = models.NewEntity(s, d.Id, v.Name, v.LinkTables, v.LinkColumns, pkId, pk)
		if err != nil {
			return err
		}
		r.CreateEntity(created)
		for _, attr := range created.MustAttributes() {
			r.CreateAttribute(attr)
		}
		return nil
	})
	if err == nil {
		if pkSettled {
			r.attrDrafts.remove(pkId)
		}
		r.refsToName(d.Id, created.NameDb())
	}

	return err
}

// updateEntity изменяет записанную таблицу e: связующая пара (её проверки до мутации), автоимена
// по выбору из put (Р1), имя — одной правкой таблиц; затем черновики следуют за именами (№18).
func (r *Repository) updateEntity(s *models.Service, e *models.Entity, v models.EntityValues) error {
	g, ops, err := r.confirmedRename(e, v.Name)
	if err != nil {
		return err
	}
	names := r.renamedTables(g, e.Id(), v.Name, ops)
	// смена связующей пары сбрасывает ручные имена m2m-сторон связки
	changed := false
	err = r.ChangeTablesNames(s, func() error {
		if changed, err = e.SetLinks(v.M2m, v.LinkColumns); err != nil {
			return err
		}
		if err := r.renameWritten(ops); err != nil {
			return err
		}
		return e.Update(v.Name)
	}, func(names models.RelationNames) error {
		if changed {
			e.ResetM2mNames(names)
		}
		return nil
	})
	if err != nil {
		return err
	}
	r.renameDrafts(g, ops)
	r.followNames(g, s.Id(), names)

	return nil
}

// refsToName переводит ссылки черновиков на записанную таблицу id (fk_table, цели связки) в её имя:
// после перечитывания id таблицы сменится, имя — нет.
func (r *Repository) refsToName(id uuid.UUID, name string) {
	ref := id.String()
	for _, d := range r.attrDrafts.items {
		if d.Values.FkTable == ref {
			d.Values.FkTable = name
		}
	}
	for _, d := range r.entityDrafts.items {
		for i, target := range d.Values.LinkTables {
			if target == ref {
				d.Values.LinkTables = slices.Clone(d.Values.LinkTables)
				d.Values.LinkTables[i] = name
			}
		}
	}
}

func (r *Repository) attributeKind() draftKind[models.AttributeValues] {
	return draftKind[models.AttributeValues]{
		store:    &r.attrDrafts,
		errorsOf: r.AttributeErrors,
		ready:    r.attributeReady,
		write:    r.writeAttribute,
	}
}

// attributeReady — таблица записана; выключенная строка PK связки (черновик без колонки на диске)
// не пишется, пока PK не включат.
func (r *Repository) attributeReady(d *Draft[models.AttributeValues]) bool {
	if _, ok := r.entities[d.ParentId]; !ok {
		return false
	}
	_, written := r.attributes[d.Id]

	return written || !d.Values.PkRow || d.Values.PrimaryKey
}

// PutAttribute сохраняет колонку id; при создании родитель — таблица или черновик таблицы entityId.
// Роли связующей колонки и строки PK задаёт сервер (FAQ 40, 57).
func (r *Repository) PutAttribute(entityId, id uuid.UUID, v models.AttributeValues, how Put) (models.FieldErrors, error) {
	parentId, err := r.attributeParent(entityId, id, how)
	if err != nil {
		return nil, err
	}
	if v, err = r.attributeValues(parentId, id, v); err != nil {
		return nil, err
	}

	return put(r, r.attributeKind(), parentId, id, v, how)
}

// attributeValues — значения правки колонки id таблицы parentId: роли задаёт сервер; строка PK
// незаписанной таблицы следует за типом (FollowPkType).
func (r *Repository) attributeValues(parentId, id uuid.UUID, v models.AttributeValues) (models.AttributeValues, error) {
	var err error
	if v.Link, v.PkRow, err = r.attributeRole(id); err != nil {
		return v, err
	}
	if _, written := r.entities[parentId]; !written && v.PkRow && v.PrimaryKey {
		v.FollowPkType(r.attrDrafts.find(id).Values, func(name string) bool {
			return !slices.ContainsFunc(r.attrDrafts.children(parentId), func(d *Draft[models.AttributeValues]) bool {
				return d.Id != id && strcase.ToSnake(d.Values.NameDb) == name
			})
		})
	}

	return v, nil
}

// attributeParent — таблица записанной колонки, черновика или виртуальной строки PK связки id;
// при создании — entityId.
func (r *Repository) attributeParent(entityId, id uuid.UUID, how Put) (uuid.UUID, error) {
	if r.attrDrafts.find(id) == nil {
		if e, err := r.pkRowEntity(id); e != nil || err != nil {
			if err != nil {
				return uuid.Nil, err
			}
			return e.Id(), nil
		}
	}
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		a, ok := r.attributes[id]
		if !ok {
			return uuid.Nil, false
		}
		return a.Entity().Id(), true
	}

	return nodeParent(how, id, entityId, written, &r.attrDrafts, r.entityExists, "attribute")
}

// writeAttribute пишет колонку: выключение PK связки (строка остаётся черновиком), включение
// (строка PK встаёт первой), изменение записанной или создание новой с id черновика.
func (r *Repository) writeAttribute(d *Draft[models.AttributeValues]) error {
	e, err := r.Entity(d.ParentId)
	if err != nil {
		return err
	}
	v := d.Values
	attr, written := r.attributes[d.Id]
	switch {
	case written && v.PkRow && !v.PrimaryKey:
		if err := r.disablePk(e, attr); err != nil {
			return err
		}
		delete(r.attributes, d.Id)
		r.attrDrafts.remove(d.Id)
		r.attrDrafts.save(d.Id, e.Id(), v)
		return nil
	case written:
		return r.updateAttribute(e, attr, v)
	}

	return r.ChangeTables(e.Service(), func() error {
		create := func() (*models.Attribute, error) { return models.NewAttribute(e, d.Id, v) }
		if v.PkRow {
			create = func() (*models.Attribute, error) { return e.EnablePk(d.Id, v) }
		}
		if err := e.ResolveFk(&v); err != nil {
			return err
		}
		a, err := create()
		if err != nil {
			return err
		}
		r.CreateAttribute(a)
		return nil
	})
}
