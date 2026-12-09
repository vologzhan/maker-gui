package models

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

const dtoName = "name"

// Dto — вложенный DTO-тип контроллера; поля могут ссылаться на него по имени.
type Dto struct {
	node       *maker.Node
	controller *Controller
	fields     []*Field
}

func (d *Dto) Id() uuid.UUID           { return d.node.Id() }
func (d *Dto) Name() string            { return strcase.ToSnake(d.node.ValueString(dtoName)) }
func (d *Dto) Controller() *Controller { return d.controller }

func (d *Dto) Fields() ([]*Field, error) {
	if d.fields == nil {
		fields, err := fieldsOf(d.node, PartDto, nil, d)
		if err != nil {
			return nil, err
		}
		d.fields = fields
	}

	return d.fields, nil
}

// Update переименовывает DTO-тип и поля, которые на него ссылаются.
func (d *Dto) Update(name string) error {
	name, err := OrDefaultName(name, DefaultDtoName, func(n string) error { return d.controller.checkDtoNameFree(n, d) })
	if err != nil {
		return err
	}

	refs, err := d.controller.typeRefs()
	if err != nil {
		return err
	}
	refs = refsTo(refs, d.Name())

	if err := d.node.SetValues(map[string]string{dtoName: name}); err != nil {
		return err
	}

	for _, r := range refs {
		r.typ.Name = strcase.ToSnake(name)
		if err := r.field.setType(r.typ); err != nil {
			return err
		}
	}

	return nil
}

// Delete удаляет DTO-тип; если на него ссылаются поля других типов — ошибка 409.
func (d *Dto) Delete() error {
	refs, err := d.controller.typeRefs()
	if err != nil {
		return err
	}
	for _, r := range refsTo(refs, d.Name()) {
		if r.field.dto != d {
			return conflict("DTO type '%s' is used by field '%s'", d.Name(), r.field.Name())
		}
	}

	if err := d.node.Delete(); err != nil {
		return err
	}

	d.controller.dtos = slices.Delete(d.controller.dtos, d)

	return nil
}

func NewDto(c *Controller, id uuid.UUID, name string) (*Dto, error) {
	if !c.node.HasNamespace("dto") {
		return nil, badRequest("template of controller '%s' has no DTO types", c.Name())
	}
	if _, err := c.Dtos(); err != nil {
		return nil, err
	}
	name, err := OrDefaultName(name, DefaultDtoName, func(n string) error { return c.checkDtoNameFree(n, nil) })
	if err != nil {
		return nil, err
	}

	node, err := c.node.CreateChild("dto", id, map[string]string{dtoName: name})
	if err != nil {
		return nil, err
	}

	return newDto(node, c, []*Field{}), nil
}

func newDto(node *maker.Node, c *Controller, fields []*Field) *Dto {
	dto := &Dto{node, c, fields}
	c.dtos = append(c.dtos, dto)

	return dto
}

// checkDtoNameFree — имя DTO-типа не скаляр и не занято DTO-типом или endpoint
// контроллера (у них одно пространство имён Go-типов).
func (c *Controller) checkDtoNameFree(name string, self *Dto) error {
	snake := strcase.ToSnake(name)
	if typeconv.IsScalar(snake) {
		return badRequest("name: '%s' is a scalar type name", snake)
	}

	endpoints, err := c.Endpoints()
	if err != nil {
		return err
	}
	for _, e := range endpoints {
		if strcase.ToSnake(e.Name()) == snake {
			return conflict("endpoint '%s' already exists in controller '%s'", snake, c.Name())
		}
	}

	dto, err := c.FindDto(name)
	if err != nil {
		return err
	}
	if dto != nil && dto != self {
		return conflict("DTO type '%s' already exists in controller '%s'", snake, c.Name())
	}

	return nil
}
