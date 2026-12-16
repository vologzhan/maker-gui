package models

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	slicesHelper "github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/util/typeconv"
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
	if errs := notReserved(name, controllerReserved); len(errs) > 0 && name != c.Name() {
		return errs
	}
	values := map[string]string{controllerName: name}
	if c.node.HasValue(controllerPath) {
		values[controllerPath] = c.pathAfter(name, path)
	}

	return c.node.SetValues(values)
}

// pathAfter — путь контроллера после Update; пустой path — прежний.
func (c *Controller) pathAfter(name, path string) string {
	if !c.node.HasValue(controllerPath) {
		return defaultControllerPath(name)
	}
	if path == "" {
		path = c.Path()
	}

	return followPath(c.Name(), c.Path(), name, path, defaultControllerPath)
}

func (c *Controller) Delete() error {
	if err := c.node.Delete(); err != nil {
		return err
	}

	c.service.controllers = slicesHelper.Delete(c.service.controllers, c)

	return nil
}

// NewController — контроллер вместе с файлами Dto его имени в обоих разделах: существующие файлы
// остаются как есть (№28, №38). Пустой path — путь по умолчанию от имени.
func NewController(service *Service, id uuid.UUID, name, path string) (*Controller, error) {
	if err := service.CheckApi(); err != nil {
		return nil, err
	}
	if errs := notReserved(name, controllerReserved); len(errs) > 0 {
		return nil, errs
	}
	if _, err := service.Controllers(); err != nil {
		return nil, err
	}
	missing, err := service.missingGroups(name)
	if err != nil {
		return nil, err
	}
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

	controller := newController(node, service, []*Endpoint{})
	for _, section := range missing {
		if _, err := NewDtoFile(service, section, uuid.New(), name); err != nil {
			return nil, err
		}
	}

	return controller, nil
}

// missingGroups — разделы, где нет файла с именем контроллера name; имя файла проверяется.
func (s *Service) missingGroups(name string) ([]Section, error) {
	var out []Section
	for _, section := range Sections {
		file, err := s.FindDtoFile(section, name)
		if err != nil {
			return nil, err
		}
		if file != nil {
			continue
		}
		if err := s.checkDtoFileName(section, SnakeName(name), nil); err != nil {
			return nil, err
		}
		out = append(out, section)
	}

	return out, nil
}

func newController(node *maker.Node, service *Service, endpoints []*Endpoint) *Controller {
	controller := &Controller{node, service, endpoints}
	service.controllers = append(service.controllers, controller)

	return controller
}
