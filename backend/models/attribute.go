package models

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

const (
	attrName     = "name"
	attrNameDb   = "name_db"
	attrTypeDb   = "type_db"
	attrTypeGo   = "type_go"
	attrDefault  = "default"
	attrFkTable  = "fk_table"
	attrFkType   = "fk_type"
	attrNullable = "nullable"
	attrPk       = "primary_key"
)

type Attribute struct {
	node   *maker.Node
	entity *Entity
}

func (a *Attribute) Id() uuid.UUID    { return a.node.Id() }
func (a *Attribute) NameDb() string   { return a.node.ValueString(attrNameDb) }
func (a *Attribute) TypeDb() string   { return a.node.ValueString(attrTypeDb) }
func (a *Attribute) Default() string  { return a.node.ValueString(attrDefault) }
func (a *Attribute) FkTable() string  { return a.node.ValueString(attrFkTable) }
func (a *Attribute) FkType() string   { return a.node.ValueString(attrFkType) }
func (a *Attribute) Nullable() bool   { return a.node.ValueBool(attrNullable) }
func (a *Attribute) PrimaryKey() bool { return a.node.ValueBool(attrPk) }
func (a *Attribute) Entity() *Entity  { return a.entity }

func (a *Attribute) Delete() error {
	if err := a.entity.service.writable(); err != nil {
		return err
	}

	err := a.node.Delete()
	if err != nil {
		return err
	}

	a.entity.attributes = slices.Delete(a.entity.attributes, a)

	return nil
}

func (a *Attribute) Update(nameDb, typeDb, def, fkTable, fkType string, nullable, pk bool) error {
	if err := a.entity.service.writable(); err != nil {
		return err
	}

	return a.node.SetValues(newAttributeValues(nameDb, typeDb, def, fkTable, fkType, nullable, pk))
}

func NewAttribute(entity *Entity, id uuid.UUID, nameDb, typeDb, def, fkTable, fkType string, nullable, pk bool) (*Attribute, error) {
	if err := entity.service.writable(); err != nil {
		return nil, err
	}

	node, err := entity.node.CreateChild("attribute", id, newAttributeValues(nameDb, typeDb, def, fkTable, fkType, nullable, pk))
	if err != nil {
		return nil, err
	}

	return newAttribute(node, entity), nil
}

func newAttribute(node *maker.Node, entity *Entity) *Attribute {
	attr := &Attribute{
		node,
		entity,
	}
	entity.attributes = append(entity.attributes, attr)

	return attr
}

func newAttributeValues(nameDb, typeDb, def, fkTable, fkType string, nullable, pk bool) map[string]string {
	return map[string]string{
		attrName:     nameDb,
		attrNameDb:   nameDb,
		attrTypeDb:   typeDb,
		attrTypeGo:   typeconv.DbToGo(typeDb),
		attrDefault:  def,
		attrFkTable:  fkTable,
		attrFkType:   fkType,
		attrNullable: typeconv.BoolToString(nullable),
		attrPk:       typeconv.BoolToString(pk),
	}
}
