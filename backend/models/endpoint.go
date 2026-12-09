package models

import (
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
)

const (
	endpointName   = "name"
	endpointMethod = "method"
	endpointPath   = "path"
	endpointDeps   = "deps"

	// defaultDeps — зависимость, которую получает новый endpoint
	defaultDeps = "rep"
)

type Endpoint struct {
	node       *maker.Node
	controller *Controller
}

func (e *Endpoint) Id() uuid.UUID           { return e.node.Id() }
func (e *Endpoint) Name() string            { return e.node.ValueString(endpointName) }
func (e *Endpoint) Controller() *Controller { return e.controller }

// Method — HTTP-метод в верхнем регистре; в коде он записан как в http.MethodGet ("Get").
func (e *Endpoint) Method() string { return strings.ToUpper(e.node.ValueString(endpointMethod)) }

// HasPath — путь задаётся отдельно от имени (иначе он выводится из имени).
func (e *Endpoint) HasPath() bool { return e.node.HasValue(endpointPath) }

// Path — путь endpoint относительно контроллера.
func (e *Endpoint) Path() string {
	if e.HasPath() {
		return e.node.ValueString(endpointPath)
	}

	return "/" + strcase.ToKebab(e.Name())
}

// FullPath — адрес, по которому endpoint доступен.
func (e *Endpoint) FullPath() string {
	return e.controller.Path() + e.Path()
}

func (e *Endpoint) Update(name, method, path string) error {
	if err := e.controller.service.writable(); err != nil {
		return err
	}

	return e.node.SetValues(newEndpointValues(name, method, path))
}

func (e *Endpoint) Delete() error {
	if err := e.controller.service.writable(); err != nil {
		return err
	}

	if err := e.node.Delete(); err != nil {
		return err
	}

	e.controller.endpoints = slices.Delete(e.controller.endpoints, e)

	return nil
}

func NewEndpoint(controller *Controller, id uuid.UUID, name, method, path string) (*Endpoint, error) {
	if err := controller.service.writable(); err != nil {
		return nil, err
	}

	values := newEndpointValues(name, method, path)
	values[endpointDeps] = defaultDeps

	node, err := controller.node.CreateChild("endpoint", id, values)
	if err != nil {
		return nil, err
	}

	return newEndpoint(node, controller), nil
}

func newEndpoint(node *maker.Node, controller *Controller) *Endpoint {
	endpoint := &Endpoint{node, controller}
	controller.endpoints = append(controller.endpoints, endpoint)

	return endpoint
}

func newEndpointValues(name, method, path string) map[string]string {
	return map[string]string{
		endpointName:   name,
		endpointMethod: methodValue(method),
		endpointPath:   path,
	}
}

// methodValue — метод в записи констант http.MethodGet: "GET" → "Get".
func methodValue(method string) string {
	method = strings.ToLower(method)
	if method == "" {
		return ""
	}

	return strings.ToUpper(method[:1]) + method[1:]
}
