package models

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

const (
	controllerName = "name"
	controllerPath = "path"
	// controllerHasEndpoints — в контроллере есть endpoint: переменная группы (g :=) в di.go
	// пишется только вместе с ними, иначе она не используется и сервис не собирается
	controllerHasEndpoints = "has_endpoints"
)

type Controller struct {
	node      *maker.Node
	service   *Service
	endpoints []*Endpoint
	dtos      []*Dto
}

func (c *Controller) Id() uuid.UUID     { return c.node.Id() }
func (c *Controller) Name() string      { return strcase.ToSnake(c.node.ValueString(controllerName)) }
func (c *Controller) Service() *Service { return c.service }

// Path — префикс адресов контроллера. Если в шаблоне пути нет, он выводится из имени.
func (c *Controller) Path() string {
	if c.node.HasValue(controllerPath) {
		return c.node.ValueString(controllerPath)
	}

	return defaultControllerPath(c.Name())
}

// ControllerPathOrDefault — путь контроллера: заданный или по умолчанию от имени.
func ControllerPathOrDefault(name, path string) string {
	if path != "" {
		return path
	}
	return defaultControllerPath(name)
}

func defaultControllerPath(name string) string {
	return "/api/" + strcase.ToKebab(name)
}

func (c *Controller) Endpoints() ([]*Endpoint, error) {
	if c.endpoints == nil {
		nodes, err := c.node.Children("endpoint")
		if err != nil {
			return nil, err
		}

		c.endpoints = make([]*Endpoint, 0, len(nodes))

		for _, node := range nodes {
			_ = newEndpoint(node, c)
		}
	}

	return c.endpoints, nil
}

// syncHasEndpoints обновляет признак непустого контроллера после создания и удаления endpoint.
func (c *Controller) syncHasEndpoints() error {
	if !c.node.HasValue(controllerHasEndpoints) {
		return nil
	}
	endpoints, err := c.Endpoints()
	if err != nil {
		return err
	}

	return c.node.SetValues(map[string]string{controllerHasEndpoints: typeconv.BoolToString(len(endpoints) > 0)})
}

func (c *Controller) MustEndpoints() []*Endpoint {
	if c.endpoints == nil {
		panic("controller: Controller.MustEndpoints: endpoints are requested before reading")
	}

	return c.endpoints
}

// Update переименовывает контроллер и задаёт путь. Путь, выведенный из старого
// имени, следует за именем (FAQ 15); заданный вручную или отредактированный — сохраняется.
func (c *Controller) Update(name, path string) error {
	values := map[string]string{controllerName: name}
	if path == "" {
		path = c.Path()
	}
	if c.node.HasValue(controllerPath) {
		values[controllerPath] = followPath(c.Name(), c.Path(), name, path, defaultControllerPath)
	}

	// имена Go-типов DTO содержат имя контроллера: ссылки собираются до переименования
	refs, err := c.typeRefs()
	if err != nil {
		return err
	}

	if err := c.node.SetValues(values); err != nil {
		return err
	}

	for _, r := range refs {
		if err := r.field.setType(r.typ); err != nil {
			return err
		}
	}

	return nil
}

// Dtos — DTO-типы контроллера; пусто, если в шаблоне их нет.
func (c *Controller) Dtos() ([]*Dto, error) {
	if c.dtos == nil {
		c.dtos = []*Dto{}
		if !c.node.HasNamespace("dto") {
			return c.dtos, nil
		}

		nodes, err := c.node.Children("dto")
		if err != nil {
			c.dtos = nil
			return nil, err
		}

		for _, node := range nodes {
			_ = newDto(node, c, nil)
		}
	}

	return c.dtos, nil
}

// FindDto ищет DTO-тип по имени без учёта записи (snake/Pascal).
func (c *Controller) FindDto(name string) (*Dto, error) {
	dtos, err := c.Dtos()
	if err != nil {
		return nil, err
	}

	for _, d := range dtos {
		if d.Name() == strcase.ToSnake(name) {
			return d, nil
		}
	}

	return nil, nil
}

func (c *Controller) dtoNames() ([]string, error) {
	dtos, err := c.Dtos()
	if err != nil {
		return nil, err
	}

	names := make([]string, len(dtos))
	for i, d := range dtos {
		names[i] = d.Name()
	}

	return names, nil
}

// TypeFields — поля контроллера (request, response, DTO-типов) с типом DTO-тип name.
func (c *Controller) TypeFields(name string) ([]*Field, error) {
	refs, err := c.typeRefs()
	if err != nil {
		return nil, err
	}
	var out []*Field
	for _, r := range refsTo(refs, name) {
		out = append(out, r.field)
	}

	return out, nil
}

// typeRefs — поля контроллера (request, response, DTO-типов), ссылающиеся на DTO-типы.
// Поля с неизвестным типом пропускаются: это не ссылки.
func (c *Controller) typeRefs() ([]typeRef, error) {
	if !c.node.HasNamespace("dto") {
		return nil, nil
	}

	var fields []*Field

	endpoints, err := c.Endpoints()
	if err != nil {
		return nil, err
	}
	for _, e := range endpoints {
		for _, part := range []Part{PartRequest, PartResponse} {
			f, err := e.fields(part)
			if err != nil {
				return nil, err
			}
			fields = append(fields, f...)
		}
	}

	dtos, err := c.Dtos()
	if err != nil {
		return nil, err
	}
	for _, d := range dtos {
		f, err := d.Fields()
		if err != nil {
			return nil, err
		}
		fields = append(fields, f...)
	}

	var refs []typeRef
	for _, f := range fields {
		t, err := f.Type()
		if err == nil && !typeconv.IsScalar(t.Name) {
			refs = append(refs, typeRef{f, t})
		}
	}

	return refs, nil
}

func (c *Controller) Delete() error {
	if err := c.node.Delete(); err != nil {
		return err
	}

	c.service.controllers = slices.Delete(c.service.controllers, c)

	return nil
}

// NewController — контроллер; пустой path — путь по умолчанию от имени.
func NewController(service *Service, id uuid.UUID, name, path string) (*Controller, error) {
	if path == "" {
		path = defaultControllerPath(name)
	}
	node, err := service.node.CreateChild("controller", id, map[string]string{
		controllerName: name,
		controllerPath: path,
	})
	if err != nil {
		return nil, err
	}

	return newController(node, service, []*Endpoint{}, []*Dto{}), nil
}

func newController(node *maker.Node, service *Service, endpoints []*Endpoint, dtos []*Dto) *Controller {
	controller := &Controller{node, service, endpoints, dtos}
	service.controllers = append(service.controllers, controller)

	return controller
}
