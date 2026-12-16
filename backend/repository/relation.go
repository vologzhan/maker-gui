package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// RenameRelation задаёт связи id имя name (пустое — автоимя, FAQ 45) и пересинхронизирует файлы
// таблиц. Связь ищется по id во всех сервисах: 404 — такой связи нет, 409 — имя занято (FAQ 46).
func (r *Repositories) RenameRelation(id uuid.UUID, name string) error {
	s, rel, err := r.findRelation(id)
	if err != nil {
		return err
	}
	if err := s.CheckRelationName(rel, name); err != nil {
		return err
	}

	return r.changeTables(s, nil, func() error { return nil }, func(names models.RelationNames) error {
		if name == "" {
			delete(names, rel.Key)
		} else {
			names[rel.Key] = name
		}

		return nil
	})
}

// findRelation — сервис и связь с id среди связей всех сервисов.
func (r *Repositories) findRelation(id uuid.UUID) (*models.Service, models.Relation, error) {
	for _, root := range r.roots {
		services, err := root.Services()
		if err != nil {
			return nil, models.Relation{}, err
		}
		for _, s := range services {
			rel, found, err := s.RelationById(id)
			if err != nil {
				return nil, models.Relation{}, err
			}
			if found {
				return s, rel, nil
			}
		}
	}

	return nil, models.Relation{}, notFound("repository: relation '%s' not found", id)
}
