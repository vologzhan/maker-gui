package models

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	slicesHelper "github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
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
	request    []*Field
	response   []*Field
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

	return defaultEndpointPath(e.Name())
}

// FullPath — адрес, по которому endpoint доступен.
func (e *Endpoint) FullPath() string {
	return e.controller.Path() + e.Path()
}

// Request — поля request в порядке кода.
func (e *Endpoint) Request() ([]*Field, error) { return e.fields(PartRequest) }

// Response — поля response в порядке кода.
func (e *Endpoint) Response() ([]*Field, error) { return e.fields(PartResponse) }

func (e *Endpoint) fields(part Part) ([]*Field, error) {
	list := &e.request
	if part == PartResponse {
		list = &e.response
	}

	if *list == nil {
		fields, err := fieldsOf(e.node, part, e, nil)
		if err != nil {
			return nil, err
		}
		*list = fields
	}

	return *list, nil
}

func (e *Endpoint) Update(name, method, path string) error {
	if err := e.controller.checkEndpointNameFree(name); err != nil {
		return err
	}

	if e.HasPath() {
		path = followPath(e.Name(), e.Path(), name, path, defaultEndpointPath)
	}

	if err := e.node.SetValues(newEndpointValues(name, method, path)); err != nil {
		return err
	}

	return e.syncPathFields()
}

// syncPathFields приводит path-поля request к параметрам path (FAQ 36): новый
// параметр — поле uuid, исчезнувший — поле удаляется, тип оставшихся сохраняется.
// Обычное поле с именем нового параметра становится path-полем.
func (e *Endpoint) syncPathFields() error {
	if !e.node.HasNamespace(partNamespace[PartRequest]) {
		return nil
	}

	fields, err := e.Request()
	if err != nil {
		return err
	}

	params := typeconv.PathParams(e.Path())

	for _, f := range slices.Clone(fields) {
		if f.isPath() && !slices.Contains(params, f.Name()) {
			if err := f.delete(); err != nil {
				return err
			}
		}
	}

	for _, param := range params {
		if err := e.addPathField(param); err != nil {
			return err
		}
	}

	return nil
}

func (e *Endpoint) addPathField(param string) error {
	for _, f := range e.request {
		if f.Name() != param {
			continue
		}
		if f.isPath() {
			return nil
		}

		tag, err := typeconv.SourceTag(typeconv.SourcePath)
		if err != nil {
			return err
		}
		return f.node.SetValues(map[string]string{fieldTag: tag})
	}

	_, err := newEndpointField(e, PartRequest, uuid.New(), param, typeconv.FieldType{Name: "uuid"}, typeconv.SourcePath)

	return err
}

func (e *Endpoint) Delete() error {
	if err := e.node.Delete(); err != nil {
		return err
	}

	e.controller.endpoints = slicesHelper.Delete(e.controller.endpoints, e)

	return nil
}

func NewEndpoint(controller *Controller, id uuid.UUID, name, method, path string) (*Endpoint, error) {
	if err := controller.checkEndpointNameFree(name); err != nil {
		return nil, err
	}

	values := newEndpointValues(name, method, path)
	values[endpointDeps] = defaultDeps

	node, err := controller.node.CreateChild("endpoint", id, values)
	if err != nil {
		return nil, err
	}

	endpoint := newEndpoint(node, controller)
	endpoint.request = []*Field{}
	endpoint.response = []*Field{}

	return endpoint, endpoint.syncPathFields()
}

// checkEndpointNameFree — имя endpoint не занято DTO-типом контроллера (одно имя Go-типа).
// Совпадение с другими endpoint проверяет обработчик: там учитываются общие пакеты типов.
func (c *Controller) checkEndpointNameFree(name string) error {
	dto, err := c.FindDto(name)
	if err != nil {
		return err
	}
	if dto != nil {
		return conflict("DTO type '%s' already exists in controller '%s'", dto.Name(), c.Name())
	}

	return nil
}

func newEndpoint(node *maker.Node, controller *Controller) *Endpoint {
	endpoint := &Endpoint{node: node, controller: controller}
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
