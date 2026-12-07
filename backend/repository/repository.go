package repository

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	models2 "github.com/vologzhan/maker-gui/backend/models"
)

type Repository struct {
	root       *models2.Root
	services   map[uuid.UUID]*models2.Service
	entities   map[uuid.UUID]*models2.Entity
	attributes map[uuid.UUID]*models2.Attribute
}

func New(mak *maker.Node) *Repository {
	return &Repository{
		models2.NewRoot(mak),
		make(map[uuid.UUID]*models2.Service),
		make(map[uuid.UUID]*models2.Entity),
		make(map[uuid.UUID]*models2.Attribute),
	}
}

func (r *Repository) Root() *models2.Root {
	return r.root
}

func (r *Repository) Service(id uuid.UUID) (*models2.Service, error) {
	s, ok := r.services[id]
	if !ok {
		return nil, fmt.Errorf("repository: service '%s' not found", id)
	}

	return s, nil
}

func (r *Repository) CreateService(s *models2.Service) {
	if _, ok := r.services[s.Id()]; !ok {
		r.services[s.Id()] = s
	}
}

func (r *Repository) Entity(id uuid.UUID) (*models2.Entity, error) {
	e, ok := r.entities[id]
	if !ok {
		return nil, fmt.Errorf("repository: entity '%s' not found", id)
	}

	return e, nil
}

func (r *Repository) CreateEntity(e *models2.Entity) {
	if _, ok := r.entities[e.Id()]; !ok {
		r.entities[e.Id()] = e
	}
}

func (r *Repository) DeleteEntity(e *models2.Entity) {
	delete(r.entities, e.Id())
}

func (r *Repository) Attribute(id uuid.UUID) (*models2.Attribute, error) {
	a, ok := r.attributes[id]
	if !ok {
		return nil, fmt.Errorf("repository: attribute '%s' not found", id)
	}

	return a, nil
}

func (r *Repository) CreateAttribute(a *models2.Attribute) {
	if _, ok := r.attributes[a.Id()]; !ok {
		r.attributes[a.Id()] = a
	}
}

func (r *Repository) DeleteAttribute(a *models2.Attribute) {
	delete(r.attributes, a.Id())
}
