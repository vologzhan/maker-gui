package models

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

const entityName = "name"
const entityNameDb = "name_db"

// entityM2m — таблица-связка many-to-many: её строка db.RegisterModel в repository/di.go (FAQ 28, 59)
const entityM2m = "m2m"

type Entity struct {
	node       *maker.Node
	service    *Service
	attributes []*Attribute
}

func (e *Entity) Id() uuid.UUID     { return e.node.Id() }
func (e *Entity) Name() string      { return strcase.ToSnake(e.node.ValueString(entityName)) }
func (e *Entity) NameDb() string    { return e.node.ValueString(entityNameDb) }
func (e *Entity) Service() *Service { return e.service }
func (e *Entity) M2m() bool         { return e.node.ValueBool(entityM2m) }

func (e *Entity) Attributes() ([]*Attribute, error) {
	if e.attributes == nil {
		nodes, err := e.node.Children("attribute")
		if err != nil {
			return nil, err
		}

		e.attributes = make([]*Attribute, 0, len(nodes))

		for _, node := range nodes {
			_ = newAttribute(node, e)
		}
	}

	return e.attributes, nil
}

func (e *Entity) MustAttributes() []*Attribute {
	if e.attributes == nil {
		panic("entity: Entity.MustAttributes: attributes are requested before reading")
	}

	return e.attributes
}

// Delete — таблица удаляется, если на неё не ссылаются FK-колонки других таблиц (409, FAQ 7);
// ссылка таблицы на себя не мешает.
func (e *Entity) Delete() error {
	if err := e.checkNotReferenced(); err != nil {
		return err
	}

	err := e.node.Delete()
	if err != nil {
		return err
	}

	e.service.entities = slices.Delete(e.service.entities, e)

	return nil
}

// checkNotReferenced — 409 со списком «таблица.колонка», если на таблицу ссылаются FK других таблиц.
func (e *Entity) checkNotReferenced() error {
	refs, err := e.referencing()
	if err != nil {
		return err
	}
	if len(refs) > 0 {
		return conflict("table '%s' is referenced by %s", e.NameDb(), strings.Join(refs, ", "))
	}

	return nil
}

// referencing — колонки других таблиц сервиса, ссылающиеся на e, в виде «таблица.колонка».
func (e *Entity) referencing() ([]string, error) {
	entities, err := e.service.Entities()
	if err != nil {
		return nil, err
	}

	var refs []string
	for _, other := range entities {
		if other == e {
			continue
		}
		attrs, err := other.Attributes()
		if err != nil {
			return nil, err
		}
		for _, a := range attrs {
			if a.FkTable() == e.NameDb() {
				refs = append(refs, other.NameDb()+"."+a.NameDb())
			}
		}
	}

	return refs, nil
}

// Update переименовывает таблицу; пустое имя — имя по умолчанию.
func (e *Entity) Update(nameDb string) error {
	nameDb, err := OrDefaultName(nameDb, DefaultEntityName, func(n string) error { return e.service.checkEntityNameFree(n, e) })
	if err != nil {
		return err
	}

	return e.node.SetValues(newEntityValues(nameDb))
}

// NewEntity создаёт таблицу; пустое имя — имя по умолчанию. links — цели связующих колонок
// связки m2m (FAQ 57): ровно две, связка сразу получает FK-колонки <цель>_id, имя по умолчанию —
// <цель1>_<цель2>; пусто — обычная таблица.
func NewEntity(service *Service, id uuid.UUID, nameDb string, links []string) (*Entity, error) {
	m2m := len(links) > 0
	if m2m && len(links) != LinkSlots {
		return nil, badRequest("link_tables: many-to-many table needs exactly %d tables", LinkSlots)
	}
	base := DefaultEntityName
	if m2m {
		base = strings.Join(links, "_")
	}
	nameDb, err := OrDefaultName(nameDb, base, func(n string) error { return service.checkEntityNameFree(n, nil) })
	if err != nil {
		return nil, err
	}

	values := newEntityValues(nameDb)
	values[entityM2m] = typeconv.BoolToString(m2m)
	node, err := service.node.CreateChild("entity", id, values)
	if err != nil {
		return nil, err
	}

	entity := newEntity(node, service, []*Attribute{})
	// новая таблица сразу получает колонку id serial primary key (FAQ 7)
	if _, err := NewAttribute(entity, uuid.New(), AttributeValues{NameDb: "id", Type: typeconv.ColumnType{Name: "int"}, PrimaryKey: true}); err != nil {
		return nil, err
	}
	for _, target := range links {
		if err := entity.newLink(target); err != nil {
			return nil, err
		}
	}

	return entity, nil
}

// newLink — связующая колонка связки: FK на target с именем <target>_id; занято (самоссылка) —
// с номером от 2: user_id, user_id_2 (связи User, User2).
func (e *Entity) newLink(target string) error {
	v := AttributeValues{Type: typeconv.ColumnType{Name: typeconv.ColumnFk}, FkTable: target}
	if err := e.ResolveFk(&v); err != nil {
		return err
	}
	name := target + "_id"
	for i := 2; ; i++ {
		err := e.CheckAttributeNameFree(name, uuid.Nil)
		if !nameTaken(err) {
			if err != nil {
				return err
			}
			break
		}
		name = target + "_id_" + strconv.Itoa(i)
	}
	v.NameDb = name
	_, err := NewAttribute(e, uuid.New(), v)

	return err
}

func newEntity(node *maker.Node, service *Service, attributes []*Attribute) *Entity {
	entity := &Entity{
		node,
		service,
		attributes,
	}
	service.entities = append(service.entities, entity)

	return entity
}

func newEntityValues(nameDb string) map[string]string {
	return map[string]string{
		entityName:   nameDb,
		entityNameDb: nameDb,
	}
}

// checkEntityNameFree — имя таблицы не занято другой таблицей сервиса (409);
// сравнение по kebab-case, как имена файлов и директорий.
func (s *Service) checkEntityNameFree(name string, self *Entity) error {
	entities, err := s.Entities()
	if err != nil {
		return err
	}
	for _, e := range entities {
		if e != self && strcase.ToKebab(e.Name()) == strcase.ToKebab(name) {
			return conflict("table '%s' already exists", e.Name())
		}
	}

	return nil
}

// LinkSlots — число связующих колонок связки (FAQ 28).
const LinkSlots = 2

// PkRowSlotId — детерминированный id выключенной строки PK связки, когда её черновика нет
// (после перезапуска, FAQ 40): UUID v5 от id связки. Id таблицы постоянен до перечитывания
// исходников, имена не годятся — таблицу могут переименовать.
func (e *Entity) PkRowSlotId() uuid.UUID {
	return uuid.NewSHA1(e.Id(), []byte("pk"))
}

// PkDisabled — PK связки выключен: ключ составной из связующих колонок (FAQ 29).
func (e *Entity) PkDisabled() (bool, error) {
	links, err := e.links()
	if err != nil || !e.M2m() {
		return false, err
	}

	for _, a := range links {
		if a.PrimaryKey() {
			return true, nil
		}
	}

	return false, nil
}

// links — записанные связующие колонки таблицы в порядке файла.
func (e *Entity) links() ([]*Attribute, error) {
	attrs, err := e.Attributes()
	if err != nil {
		return nil, err
	}
	var out []*Attribute
	for _, a := range attrs {
		if a.Link() {
			out = append(out, a)
		}
	}

	return out, nil
}

// DisablePk выключает PK связки (FAQ 29): строка PK удаляется из файла, обе связующие колонки
// получают ,pk. 409 — на связку ссылаются FK (как FAQ 7) или в файле нет двух связующих.
func (e *Entity) DisablePk(pk *Attribute) error {
	if err := e.checkNotReferenced(); err != nil {
		return err
	}
	links, err := e.links()
	if err != nil {
		return err
	}
	if len(links) != LinkSlots {
		return conflict("primary key of table '%s' can be disabled only when both link columns are set", e.NameDb())
	}
	if err := pk.node.Delete(); err != nil {
		return err
	}
	e.attributes = slices.Delete(e.attributes, pk)

	return setPrimaryKey(links, true)
}

// EnablePk включает PK связки: строка PK со значениями v встаёт первой колонкой, связующие
// теряют ,pk (FAQ 2, 29, 48).
func (e *Entity) EnablePk(id uuid.UUID, v AttributeValues) (*Attribute, error) {
	if err := e.CheckAttributeNameFree(v.NameDb, id); err != nil {
		return nil, err
	}
	links, err := e.links()
	if err != nil {
		return nil, err
	}
	if err := setPrimaryKey(links, false); err != nil {
		return nil, err
	}
	node, err := e.node.CreateChildAt("attribute", id, newAttributeValues(typeconv.ColumnType{}, v), 0)
	if err != nil {
		return nil, err
	}
	attr := &Attribute{node, e}
	e.attributes = append([]*Attribute{attr}, e.attributes...)

	return attr, nil
}

func setPrimaryKey(attrs []*Attribute, pk bool) error {
	for _, a := range attrs {
		if err := a.node.SetValues(map[string]string{attrPk: typeconv.BoolToString(pk)}); err != nil {
			return err
		}
	}

	return nil
}
