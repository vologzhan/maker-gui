package models

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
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
	// attrNullZero — тег bun nullzero: нулевое значение Go пишется как DEFAULT (nullZero)
	attrNullZero = "null_zero"

	genRandomUuid = "gen_random_uuid()"
)

type Attribute struct {
	node   *maker.Node
	entity *Entity
}

func (a *Attribute) Id() uuid.UUID    { return a.node.Id() }
func (a *Attribute) NameDb() string   { return a.node.ValueString(attrNameDb) }
func (a *Attribute) Default() string  { return a.node.ValueString(attrDefault) }
func (a *Attribute) FkTable() string  { return a.node.ValueString(attrFkTable) }
func (a *Attribute) FkType() string   { return a.node.ValueString(attrFkType) }
func (a *Attribute) Nullable() bool   { return a.node.ValueBool(attrNullable) }
func (a *Attribute) PrimaryKey() bool { return a.node.ValueBool(attrPk) }
func (a *Attribute) Entity() *Entity  { return a.entity }

func (a *Attribute) Delete() error {
	err := a.node.Delete()
	if err != nil {
		return err
	}

	a.entity.attributes = slices.Delete(a.entity.attributes, a)

	return nil
}

// Column — тип колонки из файла (type_db); ошибка — неизвестное написание типа.
func (a *Attribute) Column() (typeconv.ColumnType, error) {
	return typeconv.ParseColumnType(a.node.ValueString(attrTypeDb))
}

func (a *Attribute) Update(v AttributeValues) error {
	if err := a.entity.CheckAttributeNameFree(v.NameDb, a.Id()); err != nil {
		return err
	}
	prev := a.Values().Type

	return a.node.SetValues(newAttributeValues(prev, v))
}

func NewAttribute(entity *Entity, id uuid.UUID, v AttributeValues) (*Attribute, error) {
	if err := entity.CheckAttributeNameFree(v.NameDb, id); err != nil {
		return nil, err
	}

	node, err := entity.node.CreateChild("attribute", id, newAttributeValues(typeconv.ColumnType{}, v))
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

// newAttributeValues — значения узла колонки; prev — тип до изменения (default первичного ключа).
func newAttributeValues(prev typeconv.ColumnType, v AttributeValues) map[string]string {
	def := primaryKeyDefault(prev, v.Type, v.PrimaryKey, v.Default)
	return map[string]string{
		attrName:     v.NameDb,
		attrNameDb:   v.NameDb,
		attrTypeDb:   v.Type.Db(v.PrimaryKey),
		attrTypeGo:   v.Type.Go(),
		attrDefault:  def,
		attrFkTable:  v.FkTable,
		attrFkType:   v.FkType,
		attrNullable: typeconv.BoolToString(v.Nullable),
		attrPk:       typeconv.BoolToString(v.PrimaryKey),
		attrNullZero: typeconv.BoolToString(nullZero(v, def)),
	}
}

// nullZero — ключ и колонки с default, у которых нулевое значение Go не бывает
// настоящим (uuid, время): bun пишет вместо него DEFAULT. У bool/int/float/string
// нулевое значение осмысленно и пишется как есть; nullable (указатель) bun и так
// заменяет DEFAULT при nil.
func nullZero(v AttributeValues, def string) bool {
	if v.PrimaryKey {
		return true
	}
	switch v.Type.Name {
	case "uuid", "datetime", "date", "time":
		return def != ""
	}

	return false
}

// primaryKeyDefault — default колонки. Первичный ключ, ставший uuid, получает gen_random_uuid();
// возврат на int снимает этот default.
func primaryKeyDefault(prev, next typeconv.ColumnType, pk bool, def string) string {
	switch {
	case !pk:
		return def
	case next.Name == "uuid" && prev.Name != "uuid":
		return genRandomUuid
	case next.Name == "int" && def == genRandomUuid:
		return ""
	}

	return def
}

// CheckAttributeNameFree — имя колонки не занято другой колонкой таблицы (409):
// два поля с одним именем в struct модели не компилируются.
func (e *Entity) CheckAttributeNameFree(nameDb string, self uuid.UUID) error {
	attrs, err := e.Attributes()
	if err != nil {
		return err
	}
	for _, a := range attrs {
		if a.Id() != self && strcase.ToSnake(a.NameDb()) == strcase.ToSnake(nameDb) {
			return AttributeNameTaken(nameDb, e.Name())
		}
	}

	return nil
}

// AttributeNameTaken — ошибка 409 «колонка с таким именем уже есть».
func AttributeNameTaken(nameDb, entity string) error {
	return conflict("column '%s' already exists in table '%s'", nameDb, entity)
}
