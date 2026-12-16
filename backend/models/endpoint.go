package models

import (
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

const (
	endpointName   = "name"
	endpointMethod = "method"
	endpointPath   = "path"
	endpointBody   = "body"
	// endpointHasRequest — у функции TS есть аргумент
	endpointHasRequest = "has_request"
	// endpointSource — endpoint источника, к которому обращается метод клиента
	endpointSource    = "source"
	endpointTimeoutMs = "timeout_ms"
	endpointRetries   = "retries"
)

const (
	// emptyType — тип запроса или ответа без Dto (№8)
	emptyType = httpPackage + ".Empty"
	// httpPackage — имя пакета util/http в файле endpoint
	httpPackage = "http"
)

// endpointRefs — поле формы, в котором выбирается Dto раздела.
var endpointRefs = map[Section]string{SectionRequest: "request_id", SectionResponse: "response_id"}

// Endpoint — endpoint контроллера или метод клиента: задан либо controller, либо client.
type Endpoint struct {
	node       *maker.Node
	controller *Controller
	client     *Client
}

func (e *Endpoint) Id() uuid.UUID           { return e.node.Id() }
func (e *Endpoint) Name() string            { return e.node.ValueString(endpointName) }
func (e *Endpoint) Controller() *Controller { return e.controller }
func (e *Endpoint) Client() *Client         { return e.client }

// Source — endpoint источника `<контроллер>/<endpoint>`, к которому обращается метод клиента; пусто —
// ссылки нет.
func (e *Endpoint) Source() string { return e.node.ValueString(endpointSource) }

// SetSource задаёт ссылку метода клиента на endpoint источника; пусто — убирает её.
func (e *Endpoint) SetSource(source string) error {
	return e.node.SetValues(map[string]string{endpointSource: source})
}

// Service — сервис контроллера или клиента.
func (e *Endpoint) Service() *Service {
	if e.client != nil {
		return e.client.service
	}

	return e.controller.service
}

// Parent — id контроллера или клиента.
func (e *Endpoint) Parent() uuid.UUID {
	if e.client != nil {
		return e.client.Id()
	}

	return e.controller.Id()
}

// SetCall задаёт методу клиента таймаут и повторы; nil — как у клиента. Остальное не меняется.
func (e *Endpoint) SetCall(timeoutMs, retries *int) error {
	if errs := callErrors(timeoutMs, retries); len(errs) > 0 {
		return errs
	}

	return e.node.SetValues(map[string]string{endpointTimeoutMs: numberValue(timeoutMs), endpointRetries: numberValue(retries)})
}

// space — где ищутся Dto, выбранные в endpoint.
func (e *Endpoint) space() *dtoSpace {
	if e.client != nil {
		return &e.client.dtoSpace
	}

	return &e.controller.service.dtoSpace
}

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

// FullPath — адрес, по которому endpoint доступен. У метода клиента путь уже полный.
func (e *Endpoint) FullPath() string {
	if e.client != nil {
		return e.Path()
	}

	return e.controller.Path() + e.Path()
}

// Dto — выбранный Dto раздела; nil — http.Empty. Тип в коде, которого в разделе нет, — ошибка поля.
func (e *Endpoint) Dto(section Section) (*Dto, error) {
	typ := e.node.ValueString(string(section))
	if typ == emptyType {
		return nil, nil
	}

	dto, err := e.space().findDto(section, func(d *Dto) bool { return d.typeName() == typ })
	if err != nil {
		return nil, err
	}
	if dto == nil {
		return nil, FieldErr(endpointRefs[section], "unknown type '%s'", typ)
	}

	return dto, nil
}

// HandlerChanged — тело Handle написал человек: оно не равно заготовке maker (Р8). У метода клиента
// Handle нет.
func (e *Endpoint) HandlerChanged() bool {
	if e.client != nil {
		return false
	}

	return e.node.ValueString(endpointBody) != handlerBody(e.node.ValueString(string(SectionResponse)))
}

// handlerBody — заготовка тела Handle: без Response — 204 (№8).
func handlerBody(response string) string {
	if response == emptyType {
		return "\treturn nil, nil"
	}

	return "\tpanic(\"implement me\") // todo"
}

// HttpNameTaken — имя http в файле endpoint занято ручным импортом (net/http): http.Empty в нём не
// соберётся, пока импорту не зададут псевдоним (Р10).
func (e *Endpoint) HttpNameTaken() (bool, error) {
	// общий файл методов клиента импортирует util/http всегда
	if e.client != nil {
		return false, nil
	}

	path, err := e.node.ImportPath(httpPackage)
	if err != nil {
		return false, err
	}

	return path != e.controller.service.node.ValueString(serviceModule)+"/util/http", nil
}

// Update меняет все значения endpoint. Тело Handle меняется вместе с Response, только пока это
// нетронутая заготовка (№45).
func (e *Endpoint) Update(v EndpointValues) error {
	dtos, err := e.space().endpointDtos(v)
	if err != nil {
		return err
	}
	if err := e.checkHttpName(dtos); err != nil {
		return err
	}

	if e.client != nil {
		v.Name = SnakeName(v.Name)
	} else if e.HasPath() {
		v.Path = e.pathAfter(v)
	}
	values := newEndpointValues(v)
	e.setDtoValues(values, dtos)

	return e.node.SetValues(values)
}

// pathAfter — путь endpoint контроллера после Update.
func (e *Endpoint) pathAfter(v EndpointValues) string {
	if !e.HasPath() {
		return defaultEndpointPath(v.Name)
	}

	return followPath(e.Name(), e.Path(), v.Name, v.Path, defaultEndpointPath)
}

// checkHttpName — раздел, который становится пустым, требует свободного имени http.
func (e *Endpoint) checkHttpName(dtos map[Section]*Dto) error {
	for _, section := range Sections {
		if dtos[section] != nil || e.node.ValueString(string(section)) == emptyType {
			continue
		}
		taken, err := e.HttpNameTaken()
		if err != nil {
			return err
		}
		if taken {
			return FieldErr(endpointRefs[section], "name 'http' in the file of endpoint '%s' is taken by another import: give net/http an alias", e.Name())
		}
	}

	return nil
}

// setDtoValues добавляет к values Dto разделов dtos и нетронутую заготовку тела под новый Response.
func (e *Endpoint) setDtoValues(values map[string]string, dtos map[Section]*Dto) {
	for section, dto := range dtos {
		maps.Copy(values, endpointDtoValues(section, dto))
	}
	if response, ok := values[string(SectionResponse)]; ok && e.client == nil && !e.HandlerChanged() {
		values[endpointBody] = handlerBody(response)
	}
}

// DropDto убирает выбор раздела при удалении Dto (№20). В отличие от Update проходит и при занятом
// имени http: такой файл человек правит сам (Р10).
func (e *Endpoint) DropDto(section Section) error {
	values := map[string]string{}
	e.setDtoValues(values, map[Section]*Dto{section: nil})

	return e.node.SetValues(values)
}

// endpointDtoValues — Go- и TS-типы раздела section; dto == nil — раздел пуст.
func endpointDtoValues(section Section, dto *Dto) map[string]string {
	typ, name, full := emptyType, "", "void"
	if dto != nil {
		typ, name, full = dto.typeName(), dto.goName(), dto.typeName()
	}

	if section == SectionRequest {
		return map[string]string{
			string(section):    typ,
			"request_ts":       name,
			endpointHasRequest: typeconv.BoolToString(dto != nil),
		}
	}

	return map[string]string{string(section): typ, "response_ts": full}
}

// endpointDtos — Dto, выбранные в v; ключи — оба раздела, пустой раздел — nil.
func (s *dtoSpace) endpointDtos(v EndpointValues) (map[Section]*Dto, error) {
	out := map[Section]*Dto{}
	for _, section := range Sections {
		id := *v.dto(section)
		out[section] = nil
		if id == uuid.Nil {
			continue
		}
		dto, err := s.FindDto(section, id)
		if err != nil {
			return nil, err
		}
		if dto == nil {
			return nil, FieldErr(endpointRefs[section], "Dto is not found in %s", section)
		}
		out[section] = dto
	}

	return out, nil
}

// DtoEndpoints — endpoint всех контроллеров или методы клиента, у которых выбран Dto d.
func (s *dtoSpace) DtoEndpoints(d *Dto) ([]*Endpoint, error) {
	endpoints, err := s.listEndpoints()
	if err != nil {
		return nil, err
	}

	var out []*Endpoint
	for _, e := range endpoints {
		if e.node.ValueString(string(d.Section())) == d.typeName() {
			out = append(out, e)
		}
	}

	return out, nil
}

// endpoints — endpoint всех контроллеров сервиса.
func (s *Service) endpoints() ([]*Endpoint, error) {
	controllers, err := s.Controllers()
	if err != nil {
		return nil, err
	}

	var out []*Endpoint
	for _, c := range controllers {
		endpoints, err := c.Endpoints()
		if err != nil {
			return nil, err
		}
		out = append(out, endpoints...)
	}

	return out, nil
}

func (e *Endpoint) Delete() error {
	if err := e.node.Delete(); err != nil {
		return err
	}

	if e.client != nil {
		e.client.endpoints = slices.Delete(e.client.endpoints, e)
		return nil
	}
	e.controller.endpoints = slices.Delete(e.controller.endpoints, e)

	return e.controller.syncHasEndpoints()
}

func NewEndpoint(controller *Controller, id uuid.UUID, v EndpointValues) (*Endpoint, error) {
	if _, err := controller.Endpoints(); err != nil {
		return nil, err
	}
	values, err := controller.service.createEndpointValues(v)
	if err != nil {
		return nil, err
	}
	values[endpointBody] = handlerBody(values[string(SectionResponse)])

	node, err := controller.node.CreateChild("endpoint", id, values)
	if err != nil {
		return nil, err
	}

	endpoint := newEndpoint(node, controller)
	if err := controller.syncHasEndpoints(); err != nil {
		return nil, err
	}

	return endpoint, nil
}

// NewClientEndpoint — метод клиента. Путь — полный, по умолчанию не выводится.
func NewClientEndpoint(client *Client, id uuid.UUID, v EndpointValues) (*Endpoint, error) {
	return newClientEndpointAt(client, id, v, math.MaxInt)
}

// newClientEndpointAt — NewClientEndpoint на месте index среди методов клиента.
func newClientEndpointAt(client *Client, id uuid.UUID, v EndpointValues, index int) (*Endpoint, error) {
	if _, err := client.Endpoints(); err != nil {
		return nil, err
	}
	v.Name = SnakeName(v.Name)
	values, err := client.createEndpointValues(v)
	if err != nil {
		return nil, err
	}
	node, err := client.node.CreateChildAt("endpoint", id, values, index)
	if err != nil {
		return nil, err
	}

	endpoint := &Endpoint{node: node, client: client}
	client.endpoints = insertAt(client.endpoints, endpoint, index)

	return endpoint, nil
}

// createEndpointValues — значения шаблона нового endpoint вместе с типами выбранных Dto.
func (s *dtoSpace) createEndpointValues(v EndpointValues) (map[string]string, error) {
	dtos, err := s.endpointDtos(v)
	if err != nil {
		return nil, err
	}
	values := newEndpointValues(v)
	for section, dto := range dtos {
		maps.Copy(values, endpointDtoValues(section, dto))
	}

	return values, nil
}

func newEndpoint(node *maker.Node, controller *Controller) *Endpoint {
	endpoint := &Endpoint{node: node, controller: controller}
	controller.endpoints = append(controller.endpoints, endpoint)

	return endpoint
}

func newEndpointValues(v EndpointValues) map[string]string {
	return map[string]string{
		endpointName:      v.Name,
		endpointMethod:    methodValue(v.Method),
		endpointPath:      v.Path,
		endpointTimeoutMs: numberValue(v.TimeoutMs),
		endpointRetries:   numberValue(v.Retries),
	}
}

// numberValue — число в коде; nil — пусто.
func numberValue(n *int) string {
	if n == nil {
		return ""
	}

	return strconv.Itoa(*n)
}

// methodValue — метод в записи констант http.MethodGet: "GET" → "Get".
func methodValue(method string) string {
	method = strings.ToLower(method)
	if method == "" {
		return ""
	}

	return strings.ToUpper(method[:1]) + method[1:]
}
