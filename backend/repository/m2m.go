package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
)

// Связующие колонки связки m2m записываются сразу при создании связки (FAQ 57) и
// определяются связующей парой (Entity.Links).

// attributeRole — колонка id связующая (link) или строка PK (pkRow): записанная или черновик.
// Признаки задаёт сервер, не запрос (FAQ 40, 57).
func (r *Repository) attributeRole(id uuid.UUID) (link, pkRow bool) {
	if attr, ok := r.attributes[id]; ok {
		v := attr.Values()
		return v.Link, v.PkRow
	}
	if d := r.attrDrafts.find(id); d != nil {
		return d.Values.Link, d.Values.PkRow
	}

	return false, false
}

// DeleteAttributeDraft удаляет черновик колонки; false — черновика нет. Черновик связующей
// колонки и строки PK удалить нельзя — 409 (FAQ 8, 28).
func (r *Repository) DeleteAttributeDraft(id uuid.UUID) (bool, error) {
	link, pkRow := r.attributeRole(id)
	if link {
		return false, models.LinkNotDeletable()
	}
	if pkRow {
		return false, models.Conflict("primary key can't be deleted")
	}

	return r.DeleteDraft(id), nil
}
