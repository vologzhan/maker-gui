package repository

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	models2 "github.com/vologzhan/maker-gui/backend/models"
)

type Repository struct {
	roots      []*models2.Root
	services   map[uuid.UUID]*models2.Service
	entities   map[uuid.UUID]*models2.Entity
	attributes map[uuid.UUID]*models2.Attribute

	controllers map[uuid.UUID]*models2.Controller
	endpoints   map[uuid.UUID]*models2.Endpoint
	dtos        map[uuid.UUID]*models2.Dto
	fields      map[uuid.UUID]*models2.Field

	// черновики не забываются при перечитывании: сироты отсеиваются при сборке дерева
	attrDrafts     drafts[models2.AttributeValues]
	endpointDrafts drafts[models2.EndpointValues]
	fieldDrafts    drafts[models2.FieldValues]

	// имена по умолчанию переживают перечитывание (по путям имён)
	defaults defaultNames

	// текущие миграции по id сервиса; перечитывание забывает их (FAQ 30)
	migrations map[uuid.UUID]*migration
}

func New(sets ...models2.TemplateSet) *Repository {
	roots := make([]*models2.Root, len(sets))
	for i, set := range sets {
		roots[i] = models2.NewRoot(set)
	}

	r := &Repository{roots: roots, defaults: defaultNames{map[uuid.UUID]bool{}, map[string]bool{}}}
	r.clear()

	for _, root := range roots {
		root.OnBeforeReload(r.rememberDefaultPaths)
		root.OnReload(r.clear)
	}

	return r
}

// clear забывает прочитанные модели и текущие миграции: после перечитывания исходников их
// идентификаторы больше не действительны.
func (r *Repository) clear() {
	r.services = make(map[uuid.UUID]*models2.Service)
	r.entities = make(map[uuid.UUID]*models2.Entity)
	r.attributes = make(map[uuid.UUID]*models2.Attribute)
	r.controllers = make(map[uuid.UUID]*models2.Controller)
	r.endpoints = make(map[uuid.UUID]*models2.Endpoint)
	r.dtos = make(map[uuid.UUID]*models2.Dto)
	r.fields = make(map[uuid.UUID]*models2.Field)
	r.migrations = make(map[uuid.UUID]*migration)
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

	return nil, notFound("repository: template set '%s' not found", name)
}

func (r *Repository) Service(id uuid.UUID) (*models2.Service, error) {
	s, ok := r.services[id]
	if !ok {
		return nil, notFound("repository: service '%s' not found", id)
	}

	return s, nil
}

func (r *Repository) CreateService(s *models2.Service) {
	if _, ok := r.services[s.Id()]; !ok {
		r.services[s.Id()] = s
		r.adoptDefault(s.Id())
	}
}

func (r *Repository) Entity(id uuid.UUID) (*models2.Entity, error) {
	e, ok := r.entities[id]
	if !ok {
		return nil, notFound("repository: entity '%s' not found", id)
	}

	return e, nil
}

func (r *Repository) CreateEntity(e *models2.Entity) {
	if _, ok := r.entities[e.Id()]; !ok {
		r.entities[e.Id()] = e
		r.adoptDefault(e.Id())
	}
}

func (r *Repository) DeleteEntity(e *models2.Entity) {
	r.forget(e.Id())
	delete(r.entities, e.Id())
}

func (r *Repository) Attribute(id uuid.UUID) (*models2.Attribute, error) {
	a, ok := r.attributes[id]
	if !ok {
		return nil, notFound("repository: attribute '%s' not found", id)
	}

	return a, nil
}

func (r *Repository) CreateAttribute(a *models2.Attribute) {
	if _, ok := r.attributes[a.Id()]; !ok {
		r.attributes[a.Id()] = a
		r.adoptDefault(a.Id())
	}
}

func (r *Repository) DeleteAttribute(a *models2.Attribute) {
	r.forget(a.Id())
	delete(r.attributes, a.Id())
}

func (r *Repository) Controller(id uuid.UUID) (*models2.Controller, error) {
	c, ok := r.controllers[id]
	if !ok {
		return nil, notFound("repository: controller '%s' not found", id)
	}

	return c, nil
}

func (r *Repository) CreateController(c *models2.Controller) {
	if _, ok := r.controllers[c.Id()]; !ok {
		r.controllers[c.Id()] = c
		r.adoptDefault(c.Id())
	}
}

func (r *Repository) DeleteController(c *models2.Controller) {
	for _, e := range c.MustEndpoints() {
		r.DeleteEndpoint(e)
	}
	for _, d := range r.dtos {
		if d.Controller() == c {
			r.DeleteDto(d)
		}
	}
	r.forget(c.Id())
	delete(r.controllers, c.Id())
}

func (r *Repository) Endpoint(id uuid.UUID) (*models2.Endpoint, error) {
	e, ok := r.endpoints[id]
	if !ok {
		return nil, notFound("repository: endpoint '%s' not found", id)
	}

	return e, nil
}

func (r *Repository) CreateEndpoint(e *models2.Endpoint) {
	if _, ok := r.endpoints[e.Id()]; !ok {
		r.endpoints[e.Id()] = e
		r.adoptDefault(e.Id())
	}
}

func (r *Repository) DeleteEndpoint(e *models2.Endpoint) {
	for id, f := range r.fields {
		if f.Endpoint() == e {
			r.forget(id)
			delete(r.fields, id)
		}
	}
	r.forget(e.Id())
	delete(r.endpoints, e.Id())
}

func (r *Repository) Dto(id uuid.UUID) (*models2.Dto, error) {
	d, ok := r.dtos[id]
	if !ok {
		return nil, notFound("repository: dto '%s' not found", id)
	}

	return d, nil
}

func (r *Repository) CreateDto(d *models2.Dto) {
	if _, ok := r.dtos[d.Id()]; !ok {
		r.dtos[d.Id()] = d
		r.adoptDefault(d.Id())
	}
}

func (r *Repository) DeleteDto(d *models2.Dto) {
	for id, f := range r.fields {
		if f.Dto() == d {
			r.forget(id)
			delete(r.fields, id)
		}
	}
	r.forget(d.Id())
	delete(r.dtos, d.Id())
}

func (r *Repository) Field(id uuid.UUID) (*models2.Field, error) {
	f, ok := r.fields[id]
	if !ok {
		return nil, notFound("repository: field '%s' not found", id)
	}

	return f, nil
}

func (r *Repository) CreateField(f *models2.Field) {
	if _, ok := r.fields[f.Id()]; !ok {
		r.fields[f.Id()] = f
		r.adoptDefault(f.Id())
	}
}

func (r *Repository) DeleteField(f *models2.Field) {
	r.forget(f.Id())
	delete(r.fields, f.Id())
}

// DeleteService забывает сервис и всё прочитанное в нём.
func (r *Repository) DeleteService(s *models2.Service) {
	for id, e := range r.entities {
		if e.Service() == s {
			r.forget(id)
			delete(r.entities, id)
		}
	}
	for id, a := range r.attributes {
		if a.Entity().Service() == s {
			r.forget(id)
			delete(r.attributes, id)
		}
	}
	for id, c := range r.controllers {
		if c.Service() == s {
			r.forget(id)
			delete(r.controllers, id)
		}
	}
	for id, e := range r.endpoints {
		if e.Controller().Service() == s {
			r.forget(id)
			delete(r.endpoints, id)
		}
	}
	for id, d := range r.dtos {
		if d.Controller().Service() == s {
			r.forget(id)
			delete(r.dtos, id)
		}
	}
	for id, f := range r.fields {
		if f.Controller().Service() == s {
			r.forget(id)
			delete(r.fields, id)
		}
	}

	r.forget(s.Id())
	delete(r.services, s.Id())
	delete(r.migrations, s.Id())
}

// forget снимает отметку имени по умолчанию с удалённого узла.
func (r *Repository) forget(id uuid.UUID) {
	r.SetDefaultName(id, false)
}

// notFound — узла с таким id (или набора с таким именем) нет: 404.
func notFound(format string, args ...any) error {
	return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf(format, args...))
}
