package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/models"
)

// Таблицы и колонки через put/settle (FAQ 6, 7, 15): писатели выполняются внутри ChangeTables
// (миграция, FK, связи); модельные проверки — до мутации, их ошибки — ошибки полей (WriteErrors).

func (r *Repositories) entityKind() draftKind[models.EntityValues] {
	return draftKind[models.EntityValues]{
		store:    &r.entityDrafts,
		errorsOf: r.EntityErrors,
		ready:    func(d *Draft[models.EntityValues]) bool { return r.isService(d.ParentId) },
		write:    r.writeEntity,
	}
}

func (r *Repositories) entityExists(id uuid.UUID) bool {
	_, ok := r.entities[id]
	return ok || r.entityDrafts.has(id)
}

// PutEntity сохраняет таблицу id; при создании родитель — сервис или черновик сервиса serviceId.
func (r *Repositories) PutEntity(serviceId, id uuid.UUID, v models.EntityValues, how Put) (models.FieldErrors, error) {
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

// entityValues — значения правки таблицы id: пока черновик не записан, правка без пары не сбрасывает
// пару, выбранную раньше; снятие галочки m2m сбрасывает.
func (r *Repositories) entityValues(id uuid.UUID, v models.EntityValues) models.EntityValues {
	if d := r.entityDrafts.find(id); d != nil && v.M2m && len(v.LinkColumns)+len(v.LinkTables) == 0 {
		v.LinkColumns, v.LinkTables = d.Values.LinkColumns, d.Values.LinkTables
	}

	return v
}

// ensurePkDraft — у незаписанной таблицы id сразу есть строка PK, как у записанной.
func (r *Repositories) ensurePkDraft(id uuid.UUID) {
	if _, written := r.entities[id]; written || !r.entityDrafts.has(id) || r.pkDraft(id) != nil {
		return
	}
	r.attrDrafts.save(uuid.New(), id, models.NewPkValues())
}

// pkDraft — черновик строки PK таблицы entityId; nil — его нет.
func (r *Repositories) pkDraft(entityId uuid.UUID) *Draft[models.AttributeValues] {
	for _, d := range r.attrDrafts.children(entityId) {
		if d.Values.PkRow {
			return d
		}
	}
	return nil
}

// newTablePk — id и значения строки PK создаваемой таблицы. Черновик PK с ошибками
// остаётся поверх строки PK по умолчанию: settled = false.
func (r *Repositories) newTablePk(entityId uuid.UUID) (id uuid.UUID, v models.AttributeValues, settled bool, err error) {
	d := r.pkDraft(entityId)
	if d == nil {
		return uuid.New(), models.NewPkValues(), false, nil
	}
	errs, err := r.AttributeErrors(entityId, d.Id, d.Values)
	if err != nil {
		return uuid.Nil, models.AttributeValues{}, false, err
	}
	if len(errs) > 0 {
		return d.Id, models.NewPkValues(), false, nil
	}

	return d.Id, d.Values, true, nil
}

// writeEntity создаёт таблицу с id черновика (со строкой PK и связующими колонками) или изменяет
// записанную: сначала связка (её проверки до мутации), затем имя. Ссылки черновиков на
// созданную таблицу по id переводятся в её имя.
func (r *Repositories) writeEntity(d *Draft[models.EntityValues]) error {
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
	columns, err := r.linkDrafts(s, v)
	if err != nil {
		return err
	}
	var created *models.Entity
	err = r.ChangeTables(s, func() error {
		created, err = models.NewEntity(s, d.Id, v.Name, pkId, pk)
		if err != nil {
			return err
		}
		r.CreateEntity(created)
		for _, c := range columns {
			if _, err := models.NewAttribute(created, c.Id, c.Values); err != nil {
				return err
			}
		}
		if _, err := created.SetLinks(v.M2m, v.LinkColumns, v.LinkTables); err != nil {
			return err
		}
		for _, attr := range created.MustAttributes() {
			r.CreateAttribute(attr)
		}
		return nil
	})
	if err == nil {
		if pkSettled {
			r.attrDrafts.remove(pkId)
		}
		for _, c := range columns {
			r.attrDrafts.remove(c.Id)
		}
		r.refsToName(d.Id, created.NameDb())
	}

	return err
}

// linkDrafts — связующие колонки-черновики новой таблицы в порядке создания, с заполненной
// FK-ссылкой. Ошибки ссылок и таблиц пары — до создания таблицы.
func (r *Repositories) linkDrafts(s *models.Service, v models.EntityValues) ([]Draft[models.AttributeValues], error) {
	if err := s.CheckLinkTables(v.LinkTables); err != nil {
		return nil, err
	}
	var out []Draft[models.AttributeValues]
	for _, d := range r.attrDrafts.items {
		if !slices.Contains(v.LinkColumns, d.Id) {
			continue
		}
		c := *d
		if err := s.ResolveFk(&c.Values); err != nil {
			return nil, models.FieldErr("link_columns", "%s", err.Error())
		}
		out = append(out, c)
	}

	return out, nil
}

// updateEntity изменяет записанную таблицу e: связующая пара (её проверки до мутации), автоимена
// по выбору из put (Р1), имя — одной правкой таблиц; затем черновики следуют за именами (№18).
func (r *Repositories) updateEntity(s *models.Service, e *models.Entity, v models.EntityValues) error {
	g, ops, err := r.confirmedRename(e, v.Name)
	if err != nil {
		return err
	}
	names := r.renamedTables(g, e.Id(), v.Name, ops)
	// смена связующей пары сбрасывает ручные имена m2m-сторон связки
	changed := false
	err = r.changeTables(s, r.externalServices(g), func() error {
		if changed, err = e.SetLinks(v.M2m, v.LinkColumns, v.LinkTables); err != nil {
			return err
		}
		for _, a := range e.Links() {
			r.CreateAttribute(a)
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
func (r *Repositories) refsToName(id uuid.UUID, name string) {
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

func (r *Repositories) attributeKind() draftKind[models.AttributeValues] {
	return draftKind[models.AttributeValues]{
		store:    &r.attrDrafts,
		errorsOf: r.AttributeErrors,
		ready:    func(d *Draft[models.AttributeValues]) bool { _, ok := r.entities[d.ParentId]; return ok },
		write:    r.writeAttribute,
	}
}

// PutAttribute сохраняет колонку id; при создании родитель — таблица или черновик таблицы entityId.
// Роли связующей колонки и строки PK задаёт сервер (FAQ 40, 57).
func (r *Repositories) PutAttribute(entityId, id uuid.UUID, v models.AttributeValues, how Put) (models.FieldErrors, error) {
	parentId, err := r.attributeParent(entityId, id, how)
	if err != nil {
		return nil, err
	}

	return put(r, r.attributeKind(), parentId, id, r.attributeValues(parentId, id, v), how)
}

// attributeValues — значения правки колонки id таблицы parentId: роли задаёт сервер; строка PK
// незаписанной таблицы следует за типом (FollowPkType).
func (r *Repositories) attributeValues(parentId, id uuid.UUID, v models.AttributeValues) models.AttributeValues {
	v.Link, v.PkRow = r.attributeRole(id)
	if _, written := r.entities[parentId]; !written && v.PkRow {
		v.FollowPkType(r.attrDrafts.find(id).Values, func(name string) bool {
			return !slices.ContainsFunc(r.attrDrafts.children(parentId), func(d *Draft[models.AttributeValues]) bool {
				return d.Id != id && strcase.ToSnake(d.Values.NameDb) == name
			})
		})
	}

	return v
}

// attributeParent — таблица записанной колонки или черновика id; при создании — entityId.
func (r *Repositories) attributeParent(entityId, id uuid.UUID, how Put) (uuid.UUID, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		a, ok := r.attributes[id]
		if !ok {
			return uuid.Nil, false
		}
		return a.Entity().Id(), true
	}

	return nodeParent(how, id, entityId, written, &r.attrDrafts, r.entityExists, "attribute")
}

// writeAttribute изменяет записанную колонку или создаёт новую с id черновика.
func (r *Repositories) writeAttribute(d *Draft[models.AttributeValues]) error {
	e, err := r.Entity(d.ParentId)
	if err != nil {
		return err
	}
	v := d.Values
	if attr, written := r.attributes[d.Id]; written {
		return r.updateAttribute(e, attr, v)
	}

	return r.ChangeTables(e.Service(), func() error {
		if err := e.ResolveFk(&v); err != nil {
			return err
		}
		if err := e.ResolveEk(&v); err != nil {
			return err
		}
		a, err := models.NewAttribute(e, d.Id, v)
		if err != nil {
			return err
		}
		r.CreateAttribute(a)
		return nil
	})
}
