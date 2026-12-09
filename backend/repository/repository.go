package repository

import (
	"fmt"

	"github.com/google/uuid"
	models2 "github.com/vologzhan/maker-gui/backend/models"
)

type Repository struct {
	roots      []*models2.Root
	services   map[uuid.UUID]*models2.Service
	entities   map[uuid.UUID]*models2.Entity
	attributes map[uuid.UUID]*models2.Attribute

	controllers map[uuid.UUID]*models2.Controller
	endpoints   map[uuid.UUID]*models2.Endpoint
}

func New(sets ...models2.TemplateSet) *Repository {
	roots := make([]*models2.Root, len(sets))
	for i, set := range sets {
		roots[i] = models2.NewRoot(set)
	}

	r := &Repository{roots: roots}
	r.clear()

	for _, root := range roots {
		root.OnReload(r.clear)
	}

	return r
}

// clear забывает прочитанные модели: после перечитывания исходников их
// идентификаторы больше не действительны.
func (r *Repository) clear() {
	r.services = make(map[uuid.UUID]*models2.Service)
	r.entities = make(map[uuid.UUID]*models2.Entity)
	r.attributes = make(map[uuid.UUID]*models2.Attribute)
	r.controllers = make(map[uuid.UUID]*models2.Controller)
	r.endpoints = make(map[uuid.UUID]*models2.Endpoint)
}

// Reload перечитывает исходники всех наборов шаблонов.
func (r *Repository) Reload() error {
	for _, root := range r.roots {
		if err := root.Reload(); err != nil {
			return err
		}
	}

	return nil
}

// Roots — наборы шаблонов в порядке подключения; первый — основной.
func (r *Repository) Roots() []*models2.Root {
	return r.roots
}

// Root — набор шаблонов по имени; пустое имя — основной набор.
func (r *Repository) Root(name string) (*models2.Root, error) {
	for _, root := range r.roots {
		if name == "" || root.Name() == name {
			return root, nil
		}
	}

	return nil, fmt.Errorf("repository: template set '%s' not found", name)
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

func (r *Repository) Controller(id uuid.UUID) (*models2.Controller, error) {
	c, ok := r.controllers[id]
	if !ok {
		return nil, fmt.Errorf("repository: controller '%s' not found", id)
	}

	return c, nil
}

func (r *Repository) CreateController(c *models2.Controller) {
	if _, ok := r.controllers[c.Id()]; !ok {
		r.controllers[c.Id()] = c
	}
}

func (r *Repository) DeleteController(c *models2.Controller) {
	for _, e := range c.MustEndpoints() {
		delete(r.endpoints, e.Id())
	}
	delete(r.controllers, c.Id())
}

func (r *Repository) Endpoint(id uuid.UUID) (*models2.Endpoint, error) {
	e, ok := r.endpoints[id]
	if !ok {
		return nil, fmt.Errorf("repository: endpoint '%s' not found", id)
	}

	return e, nil
}

func (r *Repository) CreateEndpoint(e *models2.Endpoint) {
	if _, ok := r.endpoints[e.Id()]; !ok {
		r.endpoints[e.Id()] = e
	}
}

func (r *Repository) DeleteEndpoint(e *models2.Endpoint) {
	delete(r.endpoints, e.Id())
}
