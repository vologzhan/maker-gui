package repository

import (
	"fmt"
	"maps"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	models2 "github.com/vologzhan/maker-gui/models"
)

type Repositories struct {
	roots      []*models2.Root
	services   map[uuid.UUID]*models2.Service
	entities   map[uuid.UUID]*models2.Entity
	attributes map[uuid.UUID]*models2.Attribute

	controllers map[uuid.UUID]*models2.Controller
	endpoints   map[uuid.UUID]*models2.Endpoint
	files       map[uuid.UUID]*models2.DtoFile
	dtos        map[uuid.UUID]*models2.Dto
	fields      map[uuid.UUID]*models2.Field

	clients map[uuid.UUID]*models2.Client
	// clientParts — клиент, которому принадлежит файл, Dto или поле: в files, dtos и fields их нет
	clientParts map[uuid.UUID]*models2.Client

	// черновики переживают перечитывание (ссылки на узлы — через пути имён в reloadLinks);
	// потерянные и сироты отсеиваются при сборке дерева
	serviceDrafts    drafts[models2.ServiceValues]
	entityDrafts     drafts[models2.EntityValues]
	attrDrafts       drafts[models2.AttributeValues]
	controllerDrafts drafts[models2.ControllerValues]
	endpointDrafts   drafts[models2.EndpointValues]
	fileDrafts       drafts[models2.DtoFileValues]
	dtoDrafts        drafts[models2.DtoValues]
	fieldDrafts      drafts[models2.FieldValues]
	clientDrafts     drafts[models2.ClientValues]
	reloadLinks      map[string][]draftLink
	// writeLinks — снимок путей ссылок черновиков на время записи (beforeReload)
	writeLinks map[string][]draftLink
	// confirmed — выбор в окне связанных сущностей для записи узла в одном put (Р1)
	confirmed *confirmedLinks

	// текущие миграции по id сервиса; перечитывание забывает их (FAQ 30)
	migrations map[uuid.UUID]*migration
}

func New(sets ...models2.TemplateSet) *Repositories {
	roots := make([]*models2.Root, len(sets))
	for i, set := range sets {
		roots[i] = models2.NewRoot(set)
	}

	r := &Repositories{roots: roots, reloadLinks: map[string][]draftLink{}}
	r.clear()

	for _, root := range roots {
		root.OnBeforeReload(r.beforeReload)
		root.OnReload(r.clear)
	}

	return r
}

// clear забывает прочитанные модели и текущие миграции: после перечитывания исходников их
// идентификаторы больше не действительны.
func (r *Repositories) clear() {
	r.services = make(map[uuid.UUID]*models2.Service)
	r.entities = make(map[uuid.UUID]*models2.Entity)
	r.attributes = make(map[uuid.UUID]*models2.Attribute)
	r.controllers = make(map[uuid.UUID]*models2.Controller)
	r.endpoints = make(map[uuid.UUID]*models2.Endpoint)
	r.files = make(map[uuid.UUID]*models2.DtoFile)
	r.dtos = make(map[uuid.UUID]*models2.Dto)
	r.fields = make(map[uuid.UUID]*models2.Field)
	r.clients = make(map[uuid.UUID]*models2.Client)
	r.clientParts = make(map[uuid.UUID]*models2.Client)
	r.migrations = make(map[uuid.UUID]*migration)
}

// Reload перечитывает исходники всех наборов шаблонов.
func (r *Repositories) Reload() error {
	for _, root := range r.roots {
		if err := root.Reload(); err != nil {
			return err
		}
	}

	return nil
}

// Roots — наборы шаблонов в порядке подключения; первый — основной.
func (r *Repositories) Roots() []*models2.Root {
	return r.roots
}

// Root — набор шаблонов по имени; пустое имя — основной набор.
func (r *Repositories) Root(name string) (*models2.Root, error) {
	for _, root := range r.roots {
		if name == "" || root.Name() == name {
			return root, nil
		}
	}

	return nil, notFound("repository: template set '%s' not found", name)
}

func (r *Repositories) Service(id uuid.UUID) (*models2.Service, error) {
	s, ok := r.services[id]
	if !ok {
		return nil, notFound("repository: service '%s' not found", id)
	}

	return s, nil
}

func (r *Repositories) CreateService(s *models2.Service) {
	if _, ok := r.services[s.Id()]; !ok {
		r.services[s.Id()] = s
		r.adoptDraftLinks(s.Id())
	}
}

func (r *Repositories) Entity(id uuid.UUID) (*models2.Entity, error) {
	e, ok := r.entities[id]
	if !ok {
		return nil, notFound("repository: entity '%s' not found", id)
	}

	return e, nil
}

func (r *Repositories) CreateEntity(e *models2.Entity) {
	if _, ok := r.entities[e.Id()]; !ok {
		r.entities[e.Id()] = e
		r.adoptDraftLinks(e.Id())
	}
}

// DeleteEntity забывает таблицу e и её колонки.
func (r *Repositories) DeleteEntity(e *models2.Entity) {
	for id, a := range r.attributes {
		if a.Entity() == e {
			delete(r.attributes, id)
		}
	}
	delete(r.entities, e.Id())
}

func (r *Repositories) Attribute(id uuid.UUID) (*models2.Attribute, error) {
	a, ok := r.attributes[id]
	if !ok {
		return nil, notFound("repository: attribute '%s' not found", id)
	}

	return a, nil
}

func (r *Repositories) CreateAttribute(a *models2.Attribute) {
	if _, ok := r.attributes[a.Id()]; !ok {
		r.attributes[a.Id()] = a
		r.adoptDraftLinks(a.Id())
	}
}

func (r *Repositories) DeleteAttribute(a *models2.Attribute) {
	delete(r.attributes, a.Id())
}

func (r *Repositories) Controller(id uuid.UUID) (*models2.Controller, error) {
	c, ok := r.controllers[id]
	if !ok {
		return nil, notFound("repository: controller '%s' not found", id)
	}

	return c, nil
}

func (r *Repositories) CreateController(c *models2.Controller) {
	if _, ok := r.controllers[c.Id()]; !ok {
		r.controllers[c.Id()] = c
		r.adoptDraftLinks(c.Id())
	}
}

func (r *Repositories) DeleteController(c *models2.Controller) {
	for _, e := range c.MustEndpoints() {
		r.DeleteEndpoint(e)
	}
	delete(r.controllers, c.Id())
}

func (r *Repositories) Endpoint(id uuid.UUID) (*models2.Endpoint, error) {
	e, ok := r.endpoints[id]
	if !ok {
		return nil, notFound("repository: endpoint '%s' not found", id)
	}

	return e, nil
}

func (r *Repositories) CreateEndpoint(e *models2.Endpoint) {
	if _, ok := r.endpoints[e.Id()]; !ok {
		r.endpoints[e.Id()] = e
		r.adoptDraftLinks(e.Id())
	}
}

func (r *Repositories) DeleteEndpoint(e *models2.Endpoint) {
	delete(r.endpoints, e.Id())
}

func (r *Repositories) DtoFile(id uuid.UUID) (*models2.DtoFile, error) {
	f, ok := r.files[id]
	if !ok {
		return nil, notFound("repository: file '%s' not found", id)
	}

	return f, nil
}

func (r *Repositories) CreateDtoFile(f *models2.DtoFile) {
	if _, ok := r.files[f.Id()]; !ok {
		r.files[f.Id()] = f
		r.adoptDraftLinks(f.Id())
	}
}

// DeleteDtoFile забывает файл f и его Dto.
func (r *Repositories) DeleteDtoFile(f *models2.DtoFile) {
	for _, d := range r.dtos {
		if d.File() == f {
			r.DeleteDto(d)
		}
	}
	delete(r.files, f.Id())
}

func (r *Repositories) Dto(id uuid.UUID) (*models2.Dto, error) {
	d, ok := r.dtos[id]
	if !ok {
		return nil, notFound("repository: dto '%s' not found", id)
	}

	return d, nil
}

func (r *Repositories) CreateDto(d *models2.Dto) {
	if _, ok := r.dtos[d.Id()]; !ok {
		r.dtos[d.Id()] = d
		r.adoptDraftLinks(d.Id())
	}
}

func (r *Repositories) DeleteDto(d *models2.Dto) {
	for id, f := range r.fields {
		if f.Dto() == d {
			delete(r.fields, id)
		}
	}
	delete(r.dtos, d.Id())
}

func (r *Repositories) Field(id uuid.UUID) (*models2.Field, error) {
	f, ok := r.fields[id]
	if !ok {
		return nil, r.missing("field", id)
	}

	return f, nil
}

func (r *Repositories) CreateField(f *models2.Field) {
	if _, ok := r.fields[f.Id()]; !ok {
		r.fields[f.Id()] = f
		r.adoptDraftLinks(f.Id())
	}
}

func (r *Repositories) DeleteField(f *models2.Field) {
	delete(r.fields, f.Id())
}

// DeleteService забывает сервис и всё прочитанное в нём.
func (r *Repositories) DeleteService(s *models2.Service) {
	forgetOf(r.entities, s, (*models2.Entity).Service)
	forgetOf(r.attributes, s, func(a *models2.Attribute) *models2.Service { return a.Entity().Service() })
	forgetOf(r.controllers, s, (*models2.Controller).Service)
	forgetOf(r.endpoints, s, (*models2.Endpoint).Service)
	for _, f := range r.files {
		if f.Service() == s {
			r.DeleteDtoFile(f)
		}
	}
	for _, c := range r.clients {
		if c.Service() == s {
			r.forgetClient(c)
		}
	}

	delete(r.services, s.Id())
	delete(r.migrations, s.Id())
}

// forgetOf убирает из nodes узлы сервиса s.
func forgetOf[T any](nodes map[uuid.UUID]T, s *models2.Service, serviceOf func(T) *models2.Service) {
	maps.DeleteFunc(nodes, func(_ uuid.UUID, node T) bool { return serviceOf(node) == s })
}

// notFound — узла с таким id (или набора с таким именем) нет: 404.
func notFound(format string, args ...any) error {
	return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf(format, args...))
}
