package models

import (
	stdslices "slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

const (
	attrName      = "name"
	attrNameDb    = "name_db"
	attrTypeDb    = "type_db"
	attrTypeGo    = "type_go"
	attrDefault   = "default"
	attrFkTable   = "fk_table"
	attrFkColumn  = "fk_column"
	attrEkService = "ek_service"
	attrEkTable   = "ek_table"
	attrEkColumn  = "ek_column"
	attrNullable  = "nullable"
	attrPk        = "primary_key"
	attrUnique    = "unique"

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
func (a *Attribute) EkTable() string  { return a.node.ValueString(attrEkTable) }
func (a *Attribute) Nullable() bool   { return a.node.ValueBool(attrNullable) }
func (a *Attribute) PrimaryKey() bool { return a.node.ValueBool(attrPk) }
func (a *Attribute) Unique() bool     { return a.node.ValueBool(attrUnique) }

// Link — связующая колонка связки m2m: входит в связующую пару и ссылается на таблицу (FAQ 3, 7).
func (a *Attribute) Link() bool {
	return a.FkTable() != "" && a.entity.M2m() && stdslices.Contains(a.entity.Links(), a)
}

// pkRow — колонка — строка PK: единственная с ,pk. Составной ключ бывает только в файлах,
// написанных не maker-gui: строки PK у такой таблицы нет.
func (a *Attribute) pkRow() bool {
	return a.PrimaryKey() && !stdslices.ContainsFunc(a.entity.attributes, func(b *Attribute) bool {
		return b != a && b.PrimaryKey()
	})
}
func (a *Attribute) Entity() *Entity { return a.entity }

// Delete — колонка удаляется, кроме колонок PK (409, FAQ 8) и связующих колонок связки (409, FAQ 28).
func (a *Attribute) Delete() error {
	if a.Link() {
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

// Unlink разрывает связь FK или EK колонки (№1, №5): цели нет, тип int/uuid в файле прежний, данные целы.
func (a *Attribute) Unlink() error {
	return a.node.SetValues(map[string]string{
		attrFkTable: "", attrFkColumn: "", attrEkService: "", attrEkTable: "", attrEkColumn: "",
	})
}

// Column — тип колонки из файла (type_db); при цели FK — fk, при цели EK — ek. Ошибка — неизвестное написание типа.
func (a *Attribute) Column() (typeconv.ColumnType, error) {
	ct, err := typeconv.ParseColumnType(a.node.ValueString(attrTypeDb))
	switch {
	case a.FkTable() != "":
		return typeconv.ColumnType{Name: typeconv.ColumnFk}, err
	case a.EkTable() != "":
		return typeconv.ColumnType{Name: typeconv.ColumnEk}, err
	}

	return ct, err
}

// fkType — тип FK-колонки из файла (int/uuid по type_db); пусто, если колонка не FK или тип не разобран.
func (a *Attribute) fkType() string {
	if a.FkTable() == "" {
		return ""
	}

	return a.dbType()
}

// ek — ссылка EK из комментария maker (FAQ 4); тип — int/uuid из файла, пусто, если тип не разобран.
func (a *Attribute) ek() EkRef {
	ref := EkRef{Service: a.node.ValueString(attrEkService), Table: a.EkTable(), Column: a.node.ValueString(attrEkColumn)}
	if ref.Table != "" {
		ref.Type = a.dbType()
	}

	return ref
}

// dbType — логический тип колонки из type_db (int/uuid у ссылок); пусто, если тип не разобран.
func (a *Attribute) dbType() string {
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

// ResolveFk — ResolveFk таблицы, которой ещё нет.
func (s *Service) ResolveFk(v *AttributeValues) error { return s.resolveFk(v) }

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
	column, typ, err := e.PrimaryKeyTarget("fk_table")
	if err != nil {
		return err
	}
	v.FkColumn = column
	v.FkType = typ

	return nil
}

// PrimaryKeyTarget — колонка PK записанной таблицы-цели и её тип int/uuid; field — поле ошибки.
func (e *Entity) PrimaryKeyTarget(field string) (string, string, error) {
	pk, typ, err := e.primaryKey()
	if err != nil {
		return "", "", err
	}
	if pk == nil {
		return "", "", FieldErr(field, "table '%s' has no single primary key", e.NameDb())
	}
	if typ != "int" && typ != "uuid" {
		return "", "", FieldErr(field, "primary key of table '%s' must be int or uuid", e.NameDb())
	}

	return pk.NameDb(), typ, nil
}

// ResolveEk — у EK-колонки с целью выводит колонку и тип по PK записанной таблицы другого сервиса
// того же набора (FAQ 4, 39); ошибки — поля ek_service и ek_table.
func (e *Entity) ResolveEk(v *AttributeValues) error {
	if v.Type.Name != typeconv.ColumnEk {
		return nil
	}
	target, err := EkTargetService(e.service.root, v.Ek.Service, e.service)
	if err != nil {
		return err
	}
	table, err := target.EkTable(v.Ek.Table)
	if err != nil {
		return err
	}
	if table == nil {
		return FieldErr("ek_table", "table '%s' not found", v.Ek.Table)
	}
	column, typ, err := table.PrimaryKeyTarget("ek_table")
	if err != nil {
		return err
	}
	v.Ek.Column, v.Ek.Type = column, typ

	return nil
}

// EkTargetService — записанный сервис набора root с именем name, кроме own (сервис таблицы; nil у
// черновика сервиса); ошибка — поле ek_service.
func EkTargetService(root *Root, name string, own *Service) (*Service, error) {
	target, err := root.ServiceNamed(name)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, FieldErr("ek_service", "service '%s' not found", name)
	}
	if target == own {
		return nil, FieldErr("ek_service", "service '%s' is the same service", name)
	}

	return target, nil
}

// EkTable — записанная таблица сервиса с именем name, цель EK; nil — такой нет.
func (s *Service) EkTable(name string) (*Entity, error) {
	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}

	return entityByName(entities, name), nil
}

// primaryKey — строка PK таблицы и её логический тип; nil — одиночного PK нет.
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
	if err := a.entity.CheckAttributeNameFree(v.NameDb, a.Id()); err != nil {
		return err
	}

	return a.node.SetValues(newAttributeValues(prev, v))
}

// pkNames — имя PK по типу: id у int (serial), uuid у uuid.
var pkNames = map[string]string{"int": "id", "uuid": "uuid"}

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
	switch typ.Name {
	case typeconv.ColumnFk:
		typ = typeconv.ColumnType{Name: v.FkType}
	case typeconv.ColumnEk:
		typ = typeconv.ColumnType{Name: v.Ek.Type}
	}
	def := primaryKeyDefault(prev, typ, v.PkRow, v.Default)
	return map[string]string{
		attrName:      v.NameDb,
		attrNameDb:    v.NameDb,
		attrTypeDb:    typ.Db(v.PkRow),
		attrTypeGo:    typ.Go(),
		attrDefault:   def,
		attrFkTable:   v.FkTable,
		attrFkColumn:  v.FkColumn,
		attrEkService: v.Ek.Service,
		attrEkTable:   v.Ek.Table,
		attrEkColumn:  v.Ek.Column,
		attrNullable:  typeconv.BoolToString(v.Nullable),
		attrPk:        typeconv.BoolToString(v.PrimaryKey),
		// у первичного ключа UNIQUE не ставится: ключ и так уникален
		attrUnique: typeconv.BoolToString(v.Unique && !v.PkRow),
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

// followTarget — производные поля FK- или EK-колонки по PK таблицы-цели; PK нет или он не int/uuid — без
// изменений. Имя колонки не меняется (FAQ 10).
func (a *Attribute) followTarget(target *Entity) error {
	tableKey, columnKey := attrFkTable, attrFkColumn
	if a.FkTable() == "" {
		tableKey, columnKey = attrEkTable, attrEkColumn
	}
	pk, typ, err := target.primaryKey()
	if err != nil || pk == nil || typ != "int" && typ != "uuid" {
		return err
	}
	ct := typeconv.ColumnType{Name: typ}
	next := map[string]string{
		tableKey:   target.NameDb(),
		columnKey:  pk.NameDb(),
		attrTypeDb: ct.Db(a.pkRow()),
		attrTypeGo: ct.Go(),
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
