package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

// FkColumnName — имя FK-колонки id таблицы entityId на таблицу fkTable: <таблица>_<pk цели>,
// занятое — следующий свободный номер (FAQ 10, 23). Цель — записанная таблица или черновик;
// сама колонка id не учитывается среди занятых.
func (r *Repository) FkColumnName(entityId, id uuid.UUID, fkTable string) (string, error) {
	pk, err := r.targetPrimaryKey(r.parentOf(entityId), fkTable)
	if err != nil {
		return "", err
	}

	taken := draftNames(r.attrDrafts.children(entityId), columnName)
	if e, ok := r.entities[entityId]; ok {
		attrs, err := e.Attributes()
		if err != nil {
			return "", err
		}
		for _, a := range attrs {
			taken = append(taken, models.Named{Id: a.Id(), Name: a.NameDb()})
		}
	}
	taken = slices.DeleteFunc(taken, func(n models.Named) bool { return n.Id == id })

	return models.FreeName(fkTable+"_"+pk, taken, strcase.ToSnake), nil
}

// targetPrimaryKey — имя PK таблицы fkTable сервиса serviceId: записанной — по колонке PK;
// черновика — по его колонке PK, без неё id (как у новой таблицы).
func (r *Repository) targetPrimaryKey(serviceId uuid.UUID, fkTable string) (string, error) {
	if s, ok := r.services[serviceId]; ok {
		entities, err := s.Entities()
		if err != nil {
			return "", err
		}
		for _, e := range entities {
			if e.NameDb() != fkTable {
				continue
			}
			pk, err := e.PrimaryKeyName()
			if err != nil {
				return "", err
			}
			if pk == "" {
				return "", models.FieldErr("fk_table", "table '%s' has no single primary key", fkTable)
			}
			return pk, nil
		}
	}
	for _, d := range r.entityDrafts.children(serviceId) {
		if entityName(d.Values) != fkTable {
			continue
		}
		for _, a := range r.attrDrafts.children(d.Id) {
			if a.Values.PrimaryKey {
				return a.Values.NameDb, nil
			}
		}
		return "id", nil
	}

	return "", models.FieldErr("fk_table", "table '%s' not found", fkTable)
}
