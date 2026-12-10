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
	attrFkColumn = "fk_column"
	attrNullable = "nullable"
	attrPk       = "primary_key"
	attrUnique   = "unique"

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
func (a *Attribute) FkColumn() string { return a.node.ValueString(attrFkColumn) }
func (a *Attribute) Nullable() bool   { return a.node.ValueBool(attrNullable) }
func (a *Attribute) PrimaryKey() bool { return a.node.ValueBool(attrPk) }
func (a *Attribute) Unique() bool     { return a.node.ValueBool(attrUnique) }

// Link — связующая колонка связки m2m: одна из первых двух FK-колонок связки (M2m)
// в порядке файла (FAQ 57). Связка создаётся сразу с ними, новые колонки встают после.
func (a *Attribute) Link() bool {
	if !a.entity.M2m() || a.FkTable() == "" {
		return false
	}
	n := 0
	for _, x := range a.entity.attributes {
		if x.FkTable() == "" {
			continue
		}
		if x == a {
			return true
		}
		if n++; n == LinkSlots {
			return false
		}
	}

	return false
}

// pkRow — колонка — строка PK (не связующая колонка составного ключа связки).
func (a *Attribute) pkRow() bool     { return a.PrimaryKey() && !a.Link() }
func (a *Attribute) Entity() *Entity { return a.entity }

// Delete — колонка удаляется, кроме строки PK (409, FAQ 8) и связующих колонок связки (409, FAQ 28).
func (a *Attribute) Delete() error {
	if a.PrimaryKey() {
		return conflict("primary key '%s' can't be deleted", a.NameDb())
	}
	if a.Link() {
		return LinkNotDeletable()
	}
	err := a.node.Delete()
	if err != nil {
		return err
	}

	a.entity.attributes = slices.Delete(a.entity.attributes, a)

	return nil
}

// Column — тип колонки из файла (type_db); при цели FK — fk. Ошибка — неизвестное написание типа.
func (a *Attribute) Column() (typeconv.ColumnType, error) {
	ct, err := typeconv.ParseColumnType(a.node.ValueString(attrTypeDb))
	if a.FkTable() != "" {
		return typeconv.ColumnType{Name: typeconv.ColumnFk}, err
	}

	return ct, err
}

// fkType — тип FK-колонки из файла (int/uuid по type_db); пусто, если колонка не FK или тип не разобран.
func (a *Attribute) fkType() string {
	if a.FkTable() == "" {
		return ""
	}
	ct, err := typeconv.ParseColumnType(a.node.ValueString(attrTypeDb))
	if err != nil {
		return ""
	}

	return ct.Name
}

// ResolveFk — у FK-колонки с целью выводит колонку (PK таблицы-цели) и тип FK (int/uuid по типу PK, FAQ 1, 5, 9).
// Цель — не таблица сервиса — 400 (№2); у цели нет PK или тип PK не int/uuid — 409.
func (e *Entity) ResolveFk(v *AttributeValues) error {
	if v.Type.Name != typeconv.ColumnFk || v.FkTable == "" {
		return nil
	}
	entities, err := e.service.Entities()
	if err != nil {
		return err
	}
	for _, target := range entities {
		if target.NameDb() == v.FkTable {
			return target.fillFkFromPrimaryKey(v)
		}
	}

	return badRequest("fk_table '%s' is not a table of this service", v.FkTable)
}

func (e *Entity) fillFkFromPrimaryKey(v *AttributeValues) error {
	pk, typ, err := e.primaryKey()
	if err != nil {
		return err
	}
	if pk == nil {
		return conflict("table '%s' has no single primary key", e.NameDb())
	}
	if typ != "int" && typ != "uuid" {
		return conflict("primary key of table '%s' must be int or uuid", e.NameDb())
	}
	v.FkColumn = pk.NameDb()
	v.FkType = typ

	return nil
}

// primaryKey — строка PK таблицы и её логический тип; nil — одиночного PK нет (у связки с
// выключенным PK ключ составной из связующих колонок, FAQ 29).
func (e *Entity) primaryKey() (*Attribute, string, error) {
	attrs, err := e.Attributes()
	if err != nil {
		return nil, "", err
	}
	for _, a := range attrs {
		if !a.pkRow() {
			continue
		}
		ct, err := a.Column()
		if err != nil {
			return nil, "", err
		}
		return a, ct.Name, nil
	}

	return nil, "", nil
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
// FK-колонка хранится как int/uuid (тип PK цели), см. ResolveFk.
func newAttributeValues(prev typeconv.ColumnType, v AttributeValues) map[string]string {
	typ := v.Type
	if typ.Name == typeconv.ColumnFk {
		typ = typeconv.ColumnType{Name: v.FkType}
	}
	def := primaryKeyDefault(prev, typ, v.PrimaryKey && !v.Link, v.Default)
	return map[string]string{
		attrName:     v.NameDb,
		attrNameDb:   v.NameDb,
		attrTypeDb:   typ.Db(v.PrimaryKey && !v.Link),
		attrTypeGo:   typ.Go(),
		attrDefault:  def,
		attrFkTable:  v.FkTable,
		attrFkColumn: v.FkColumn,
		attrNullable: typeconv.BoolToString(v.Nullable),
		attrPk:       typeconv.BoolToString(v.PrimaryKey),
		attrUnique:   typeconv.BoolToString(v.Unique),
	}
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

	return e.checkRelationNameFree(nameDb)
}

// AttributeNameTaken — ошибка 409 «колонка с таким именем уже есть».
func AttributeNameTaken(nameDb, entity string) error {
	return conflict("column '%s' already exists in table '%s'", nameDb, entity)
}

// followTarget — производные поля FK-колонки по PK таблицы-цели; PK нет или он не int/uuid — без изменений.
func (a *Attribute) followTarget(target *Entity) error {
	pk, typ, err := target.primaryKey()
	if err != nil || pk == nil || typ != "int" && typ != "uuid" {
		return err
	}
	ct := typeconv.ColumnType{Name: typ}
	next := map[string]string{
		attrFkTable:  target.NameDb(),
		attrFkColumn: pk.NameDb(),
		attrTypeDb:   ct.Db(a.pkRow()),
		attrTypeGo:   ct.Go(),
	}
	for key, value := range next {
		if a.node.ValueString(key) != value {
			return a.node.SetValues(next)
		}
	}

	return nil
}

// LinkNotDeletable — ошибка 409 «связующую колонку связки не удалить» (FAQ 28).
func LinkNotDeletable() error {
	return conflict("link column of many-to-many table can't be deleted")
}
