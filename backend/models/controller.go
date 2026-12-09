package models

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
)

const (
	controllerName = "name"
	controllerPath = "path"
)

type Controller struct {
	node      *maker.Node
	service   *Service
	endpoints []*Endpoint
}

func (c *Controller) Id() uuid.UUID     { return c.node.Id() }
func (c *Controller) Name() string      { return c.node.ValueString(controllerName) }
func (c *Controller) Service() *Service { return c.service }

// Path — префикс адресов контроллера. Если в шаблоне пути нет, он выводится из имени.
func (c *Controller) Path() string {
	if c.node.HasValue(controllerPath) {
		return c.node.ValueString(controllerPath)
	}

	return defaultControllerPath(c.Name())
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

func (c *Controller) MustEndpoints() []*Endpoint {
	if c.endpoints == nil {
		panic("controller: Controller.MustEndpoints: endpoints are requested before reading")
	}

	return c.endpoints
}

// Update переименовывает контроллер. Путь, выведенный из старого имени,
// меняется вместе с именем; заданный вручную путь сохраняется.
func (c *Controller) Update(name string) error {
	if err := c.service.writable(); err != nil {
		return err
	}

	values := map[string]string{controllerName: name}
	if c.node.HasValue(controllerPath) && c.Path() == defaultControllerPath(c.Name()) {
		values[controllerPath] = defaultControllerPath(name)
	}

	return c.node.SetValues(values)
}

func (c *Controller) Delete() error {
	if err := c.service.writable(); err != nil {
		return err
	}

	if err := c.node.Delete(); err != nil {
		return err
	}

	c.service.controllers = slices.Delete(c.service.controllers, c)

	return nil
}

func NewController(service *Service, id uuid.UUID, name string) (*Controller, error) {
	if err := service.writable(); err != nil {
		return nil, err
	}

	node, err := service.node.CreateChild("controller", id, map[string]string{
		controllerName: name,
		controllerPath: defaultControllerPath(name),
	})
	if err != nil {
		return nil, err
	}

	return newController(node, service, []*Endpoint{}), nil
}

func newController(node *maker.Node, service *Service, endpoints []*Endpoint) *Controller {
	controller := &Controller{node, service, endpoints}
	service.controllers = append(service.controllers, controller)

	return controller
}
