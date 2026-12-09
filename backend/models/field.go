package models

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	slicesHelper "github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// Part — где лежит поле: в request или response endpoint либо в DTO-типе.
type Part string

const (
	PartRequest  Part = "request"
	PartResponse Part = "response"
	PartDto      Part = "dto"
)

// partNamespace — namespace поля в шаблоне maker.
var partNamespace = map[Part]string{PartRequest: "input", PartResponse: "output", PartDto: "prop"}

const (
	fieldName     = "name"
	fieldTypeGo   = "type_go"
	fieldTypeTs   = "type_ts"
	fieldArray    = "array"
	fieldOptional = "optional"
	fieldTag      = "tag"
)

type Field struct {
	node     *maker.Node
	part     Part
	endpoint *Endpoint
	dto      *Dto
}

func (f *Field) Id() uuid.UUID       { return f.node.Id() }
func (f *Field) Name() string        { return strcase.ToSnake(f.node.ValueString(fieldName)) }
func (f *Field) Part() Part          { return f.part }
func (f *Field) Endpoint() *Endpoint { return f.endpoint }
func (f *Field) Dto() *Dto           { return f.dto }
func (f *Field) Controller() *Controller {
	if f.dto != nil {
		return f.dto.controller
	}
	return f.endpoint.controller
}

// ParentId — id endpoint или DTO-типа, в котором лежит поле.
func (f *Field) ParentId() uuid.UUID {
	if f.dto != nil {
		return f.dto.Id()
	}
	return f.endpoint.Id()
}

// Type — логический тип поля по Go-типу в коде; неизвестный тип — ошибка с именем поля.
func (f *Field) Type() (typeconv.FieldType, error) {
	c := f.Controller()
	dtos, err := c.dtoNames()
	if err != nil {
		return typeconv.FieldType{}, err
	}

	name, err := typeconv.FromTypeGo(f.node.ValueString(fieldTypeGo), c.Name(), dtos)
	if err != nil {
		return typeconv.FieldType{}, fmt.Errorf("field '%s': %w", f.Name(), err)
	}

	return typeconv.FieldType{
		Name:     name,
		Array:    f.node.ValueBool(fieldArray),
		Optional: f.node.ValueBool(fieldOptional),
	}, nil
}

// Source — источник поля request (path, query, body); у остальных полей пусто.
func (f *Field) Source() string {
	if f.part != PartRequest {
		return ""
	}

	source, err := typeconv.TagSource(f.node.ValueString(fieldTag))
	if err != nil {
		return ""
	}

	return source
}

func (f *Field) isPath() bool { return f.Source() == typeconv.SourcePath }

// Update меняет поле. Path-поле нельзя переименовать и сменить ему источник,
// обычное поле нельзя сделать path-полем: path-поля следуют за path endpoint.
func (f *Field) Update(name string, t typeconv.FieldType, source string) error {
	if f.isPath() && strcase.ToSnake(name) != f.Name() {
		return badRequest("path field '%s' is renamed by changing the endpoint path", f.Name())
	}
	if f.isPath() && source != typeconv.SourcePath {
		return badRequest("path field '%s' must stay in path", f.Name())
	}
	if f.part == PartRequest && !f.isPath() && source == typeconv.SourcePath {
		return badRequest("path fields follow the endpoint path: add ':%s' to it", strcase.ToSnake(name))
	}

	if err := checkFieldNameFree(*f.siblings(), name, f); err != nil {
		return err
	}

	values, err := fieldValues(f.Controller(), f.part, name, t, source)
	if err != nil {
		return err
	}

	return f.node.SetValues(values)
}

// Delete удаляет поле; path-поле удаляется только вместе с параметром пути.
func (f *Field) Delete() error {
	if f.isPath() {
		return badRequest("path field '%s' is removed by changing the endpoint path", f.Name())
	}

	return f.delete()
}

func (f *Field) delete() error {
	if err := f.node.Delete(); err != nil {
		return err
	}

	siblings := f.siblings()
	*siblings = slicesHelper.Delete(*siblings, f)

	return nil
}

// setType записывает тип заново: имя Go-типа DTO зависит от имён контроллера и DTO-типа.
func (f *Field) setType(t typeconv.FieldType) error {
	return f.node.SetValues(typeValues(f.Controller().Name(), t))
}

func (f *Field) siblings() *[]*Field {
	switch f.part {
	case PartRequest:
		return &f.endpoint.request
	case PartResponse:
		return &f.endpoint.response
	default:
		return &f.dto.fields
	}
}

// NewEndpointField создаёт поле request или response. Path-поля создаются только
// из параметров path endpoint.
func NewEndpointField(e *Endpoint, part Part, id uuid.UUID, name string, t typeconv.FieldType, source string) (*Field, error) {
	if err := checkEndpointPart(part, name, source); err != nil {
		return nil, err
	}

	return newEndpointField(e, part, id, name, t, source)
}

// checkEndpointPart — поле endpoint лежит в request или response; path-поля руками не создаются.
func checkEndpointPart(part Part, name, source string) error {
	if part != PartRequest && part != PartResponse {
		return badRequest("part: '%s' must be request or response", part)
	}
	if part == PartRequest && source == typeconv.SourcePath {
		return badRequest("path fields follow the endpoint path: add ':%s' to it", strcase.ToSnake(name))
	}

	return nil
}

// CheckEndpointDraftField проверяет поле черновика endpoint (узла endpoint ещё нет)
// так же, как поле настоящего: часть, поля у шаблона, тип, источник, имя не занято
// параметром path. Незаполненные тип и источник допустимы — поле останется черновиком.
func CheckEndpointDraftField(c *Controller, path string, v FieldValues) error {
	if err := checkEndpointPart(v.Part, v.Name, v.Source); err != nil {
		return err
	}
	if !c.Service().HasFields() {
		return badRequest("template of service '%s' has no DTO fields", c.Service().Name())
	}
	if v.Type.Name != "" {
		if err := checkFieldType(c, v.Type.Name); err != nil {
			return err
		}
	}
	if v.Part != PartRequest {
		return nil
	}
	if v.Source != "" {
		if _, err := sourceTag(v.Source); err != nil {
			return err
		}
	}
	if slices.Contains(typeconv.PathParams(path), strcase.ToSnake(v.Name)) {
		return FieldNameTaken(v.Name)
	}

	return nil
}

// FieldNameTaken — имя поля уже занято в своей части.
func FieldNameTaken(name string) error {
	return conflict("field '%s' already exists", strcase.ToSnake(name))
}

func newEndpointField(e *Endpoint, part Part, id uuid.UUID, name string, t typeconv.FieldType, source string) (*Field, error) {
	if !e.node.HasNamespace(partNamespace[part]) {
		return nil, badRequest("template of endpoint '%s' has no DTO fields", e.Name())
	}

	field := &Field{part: part, endpoint: e}
	siblings := field.siblings()
	if _, err := e.fields(part); err != nil {
		return nil, err
	}

	return createField(field, e.node, siblings, id, name, t, source)
}

// NewDtoField создаёт поле DTO-типа.
func NewDtoField(d *Dto, id uuid.UUID, name string, t typeconv.FieldType) (*Field, error) {
	if _, err := d.Fields(); err != nil {
		return nil, err
	}

	field := &Field{part: PartDto, dto: d}

	return createField(field, d.node, &d.fields, id, name, t, "")
}

func createField(field *Field, parent *maker.Node, siblings *[]*Field, id uuid.UUID, name string, t typeconv.FieldType, source string) (*Field, error) {
	if err := checkFieldNameFree(*siblings, name, nil); err != nil {
		return nil, err
	}

	values, err := fieldValues(field.Controller(), field.part, name, t, source)
	if err != nil {
		return nil, err
	}

	node, err := parent.CreateChild(partNamespace[field.part], id, values)
	if err != nil {
		return nil, err
	}

	field.node = node
	*siblings = append(*siblings, field)

	return field, nil
}

func checkFieldNameFree(siblings []*Field, name string, self *Field) error {
	for _, f := range siblings {
		if f != self && f.Name() == strcase.ToSnake(name) {
			return FieldNameTaken(name)
		}
	}

	return nil
}

func fieldValues(c *Controller, part Part, name string, t typeconv.FieldType, source string) (map[string]string, error) {
	if err := checkFieldType(c, t.Name); err != nil {
		return nil, err
	}

	values := typeValues(c.Name(), t)
	values[fieldName] = name

	if part == PartRequest {
		tag, err := sourceTag(source)
		if err != nil {
			return nil, err
		}
		values[fieldTag] = tag
	}

	return values, nil
}

// checkFieldType — тип поля: скаляр или DTO-тип контроллера.
func checkFieldType(c *Controller, name string) error {
	if typeconv.IsScalar(name) {
		return nil
	}

	dto, err := c.FindDto(name)
	if err != nil {
		return err
	}
	if dto == nil {
		return badRequest("type: '%s' is neither a scalar %v nor a DTO type of controller '%s'", name, typeconv.Scalars, c.Name())
	}

	return nil
}

// sourceTag — тег Go источника поля request; неизвестный источник — 400.
func sourceTag(source string) (string, error) {
	tag, err := typeconv.SourceTag(source)
	if err != nil {
		return "", badRequest("source: '%s' must be one of path, query, body", source)
	}

	return tag, nil
}

func typeValues(controller string, t typeconv.FieldType) map[string]string {
	return map[string]string{
		fieldTypeGo:   typeconv.TypeGo(t.Name, controller),
		fieldTypeTs:   typeconv.TypeTs(t.Name, controller),
		fieldArray:    typeconv.BoolToString(t.Array),
		fieldOptional: typeconv.BoolToString(t.Optional),
	}
}

func newField(node *maker.Node, part Part, endpoint *Endpoint, dto *Dto) *Field {
	return &Field{node, part, endpoint, dto}
}

// fieldsOf читает поля узла из namespace части.
func fieldsOf(node *maker.Node, part Part, endpoint *Endpoint, dto *Dto) ([]*Field, error) {
	nspace := partNamespace[part]
	if !node.HasNamespace(nspace) {
		return []*Field{}, nil
	}

	nodes, err := node.Children(nspace)
	if err != nil {
		return nil, err
	}

	out := make([]*Field, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, newField(n, part, endpoint, dto))
	}

	return out, nil
}

// typeRef — поле, тип которого ссылается на DTO-тип.
type typeRef struct {
	field *Field
	typ   typeconv.FieldType
}

func refsTo(refs []typeRef, dto string) []typeRef {
	return slices.DeleteFunc(slices.Clone(refs), func(r typeRef) bool { return r.typ.Name != dto })
}
