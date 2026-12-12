package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// Связующие колонки связки m2m записываются сразу при создании связки (FAQ 57) и
// определяются связующей парой (Entity.Links); виртуальной бывает только выключенная строка PK.

// virtualPkRow — id выключенной строки PK связки без черновика (после перезапуска, FAQ 40);
// false — PK включён или черновик строки есть.
func (r *Repository) virtualPkRow(e *models.Entity) (uuid.UUID, bool, error) {
	disabled, err := e.PkDisabled()
	if err != nil || !disabled {
		return uuid.Nil, false, err
	}
	if slices.ContainsFunc(r.attrDrafts.children(e.Id()), func(d *Draft[models.AttributeValues]) bool { return d.Values.PkRow }) {
		return uuid.Nil, false, nil
	}

	return e.PkRowSlotId(), true, nil
}

// pkRowEntity — связка, у которой id — виртуальная выключенная строка PK; nil — такой нет.
func (r *Repository) pkRowEntity(id uuid.UUID) (*models.Entity, error) {
	for _, e := range r.entities {
		pk, ok, err := r.virtualPkRow(e)
		if err != nil {
			return nil, err
		}
		if ok && pk == id {
			return e, nil
		}
	}

	return nil, nil
}

// attributeRole — колонка id связующая (link, только записанная) или строка PK (pkRow):
// записанная, черновик или виртуальная. Признаки задаёт сервер, не запрос (FAQ 40, 57).
func (r *Repository) attributeRole(id uuid.UUID) (link, pkRow bool, err error) {
	if attr, ok := r.attributes[id]; ok {
		v := attr.Values()
		return v.Link, v.PkRow, nil
	}
	if d := r.attrDrafts.find(id); d != nil {
		return d.Values.Link, d.Values.PkRow, nil
	}
	e, err := r.pkRowEntity(id)

	return false, e != nil, err
}

// virtualPkRowNode — узел дерева выключенной строки PK без черновика: id/int (FAQ 40).
func (r *Repository) virtualPkRowNode(e *models.Entity) (*AttributeNode, error) {
	id, ok, err := r.virtualPkRow(e)
	if err != nil || !ok {
		return nil, err
	}
	v := models.AttributeValues{NameDb: "id", Type: typeconv.ColumnType{Name: "int"}, PkRow: true}

	return &AttributeNode{Id: id, Values: v, Draft: true}, nil
}

// DeleteAttributeDraft удаляет черновик колонки; false — черновика нет. Черновик поверх
// связующей колонки и выключенную строку PK (черновик или виртуальную) удалить нельзя — 409 (FAQ 8, 28).
func (r *Repository) DeleteAttributeDraft(id uuid.UUID) (bool, error) {
	link, pkRow, err := r.attributeRole(id)
	if err != nil {
		return false, err
	}
	if link {
		return false, models.LinkNotDeletable()
	}
	if pkRow {
		return false, models.Conflict("primary key can't be deleted")
	}

	return r.DeleteDraft(id), nil
}
