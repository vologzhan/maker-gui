package models

import (
	stdslices "slices"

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

// Link — связующая колонка связки m2m: входит в связующую пару и ссылается на таблицу (FAQ 3, 7).
func (a *Attribute) Link() bool { return a.FkTable() != "" && a.inPair() }

// inPair — колонка входит в связующую пару связки (Entity.Links), с целью или без (№6).
func (a *Attribute) inPair() bool {
	return a.entity.M2m() && stdslices.Contains(a.entity.Links(), a)
}

// pkRow — колонка — строка PK: с ,pk вне связующей пары (в паре ,pk — составной ключ, №6).
func (a *Attribute) pkRow() bool     { return a.PrimaryKey() && !a.inPair() }
func (a *Attribute) Entity() *Entity { return a.entity }

// Delete — колонка удаляется, кроме строки PK (409, FAQ 8), связующих колонок связки и колонок
// составного ключа связки без цели (409, FAQ 28, №6).
func (a *Attribute) Delete() error {
	if a.Link() || a.PrimaryKey() && a.inPair() {
		return LinkNotDeletable()
	}
	if a.PrimaryKey() {
		return conflict("primary key '%s' can't be deleted", a.NameDb())
	}
	err := a.node.Delete()
	if err != nil {
		return err
	}

	a.entity.attributes = slices.Delete(a.entity.attributes, a)

	return nil
}

// Unlink разрывает связь колонки (№1, №5): цели нет, тип int/uuid в файле прежний, данные целы.
func (a *Attribute) Unlink() error {
	return a.node.SetValues(map[string]string{attrFkTable: "", attrFkColumn: ""})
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
	return e.service.resolveFk(v)
}

// resolveFk — ResolveFk в таблицах сервиса; ошибки — поля fk_table (до записи, FAQ 15).
func (s *Service) resolveFk(v *AttributeValues) error {
	if v.Type.Name != typeconv.ColumnFk || v.FkTable == "" {
		return nil
	}
	entities, err := s.Entities()
	if err != nil {
		return err
	}
	for _, target := range entities {
		if target.NameDb() == v.FkTable {
			return target.fillFkFromPrimaryKey(v)
		}
	}

	return FieldErr("fk_table", "table '%s' not found", v.FkTable)
}

func (e *Entity) fillFkFromPrimaryKey(v *AttributeValues) error {
	pk, typ, err := e.primaryKey()
	if err != nil {
		return err
	}
	if pk == nil {
		return FieldErr("fk_table", "table '%s' has no single primary key", e.NameDb())
	}
	if typ != "int" && typ != "uuid" {
		return FieldErr("fk_table", "primary key of table '%s' must be int or uuid", e.NameDb())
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

// PrimaryKeyName — имя колонки PK записанной таблицы; "" — PK нет.
func (e *Entity) PrimaryKeyName() (string, error) {
	pk, _, err := e.primaryKey()
	if err != nil || pk == nil {
		return "", err
	}

	return pk.NameDb(), nil
}

func (a *Attribute) Update(v AttributeValues) error {
	prev := a.Values().Type
	a.pkNameByType(prev, &v)
	if err := a.entity.CheckAttributeNameFree(v.NameDb, a.Id()); err != nil {
		return err
	}

	return a.node.SetValues(newAttributeValues(prev, v))
}

// pkNames — имя PK по типу: id у int (serial), uuid у uuid.
var pkNames = map[string]string{"int": "id", "uuid": "uuid"}

// pkNameByType — имя строки PK после правки v (PkNameAfter); свободно — не занято другой колонкой.
func (a *Attribute) pkNameByType(prev typeconv.ColumnType, v *AttributeValues) {
	if !a.pkRow() || !v.PrimaryKey {
		return
	}
	v.NameDb = PkNameAfter(a.NameDb(), prev, v.Type, v.NameDb, func(name string) bool {
		return a.entity.CheckAttributeNameFree(name, a.Id()) == nil
	})
}

// PkNameAfter — итоговое имя строки PK: PK с именем по прежнему типу (id/uuid), имя которого в
// правке не меняется (name == prevName), при смене типа получает имя по новому типу, если оно
// свободно (free); заданное вручную имя остаётся. Одна функция для записи и для списка связей.
func PkNameAfter(prevName string, prev, next typeconv.ColumnType, name string, free func(string) bool) string {
	if name != prevName {
		return name
	}
	if n, ok := pkNameFor(prev, next, name); ok && free(n) {
		return n
	}

	return name
}

// pkNameFor — имя PK по новому типу; false — тип не сменился или имя name задано вручную.
func pkNameFor(prev, typ typeconv.ColumnType, name string) (string, bool) {
	next, ok := pkNames[typ.Name]

	return next, ok && prev.Name != typ.Name && name == pkNames[prev.Name]
}

// NewPkValues — строка PK новой таблицы: id serial primary key (FAQ 7).
func NewPkValues() AttributeValues {
	return AttributeValues{NameDb: "id", Type: typeconv.ColumnType{Name: "int"}, PrimaryKey: true, PkRow: true}
}

// FollowPkType — имя и default строки PK незаписанной таблицы после смены типа, как у записанной
// (Attribute.Update); prev — значения до правки, nameFree — имя не занято другой колонкой.
func (v *AttributeValues) FollowPkType(prev AttributeValues, nameFree func(string) bool) {
	v.NameDb = PkNameAfter(prev.NameDb, prev.Type, v.Type, v.NameDb, nameFree)
	v.Default = primaryKeyDefault(prev.Type, v.Type, true, v.Default)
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
	pkRow := v.PkRow && v.PrimaryKey
	def := primaryKeyDefault(prev, typ, pkRow, v.Default)
	return map[string]string{
		attrName:     v.NameDb,
		attrNameDb:   v.NameDb,
		attrTypeDb:   typ.Db(pkRow),
		attrTypeGo:   typ.Go(),
		attrDefault:  def,
		attrFkTable:  v.FkTable,
		attrFkColumn: v.FkColumn,
		attrNullable: typeconv.BoolToString(v.Nullable),
		attrPk:       typeconv.BoolToString(v.PrimaryKey),
		// у первичного ключа UNIQUE не ставится: ключ и так уникален
		attrUnique: typeconv.BoolToString(v.Unique && !pkRow),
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
	return NameTaken("name_db", "column '%s' already exists in table '%s'", nameDb, entity)
}

// followTarget — производные поля FK-колонки по PK таблицы-цели; PK нет или он не int/uuid — без изменений.
// Имя колонки не меняется (FAQ 10).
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
