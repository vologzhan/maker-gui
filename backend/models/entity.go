package models

import (
	"fmt"
	stdslices "slices"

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
	// pair — явная связующая пара (id колонок): прочитанная из файлов в Service.Entities или заданная
	// правкой; nil — пары нет, действует правило №9 (Links); пустая — пары нет и правило №9 не
	// действует (разорванная пара, Р7). Колонка пары может остаться без цели (№6).
	pair []uuid.UUID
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

// Delete удаляет таблицу. Ссылки на неё разбирает список связанных сущностей до удаления
// (DeleteTableLinks, TASK п. 4).
func (e *Entity) Delete() error {
	err := e.node.Delete()
	if err != nil {
		return err
	}

	e.service.entities = slices.Delete(e.service.entities, e)

	return nil
}

// Update переименовывает таблицу.
func (e *Entity) Update(nameDb string) error {
	if err := e.service.checkEntityNameFree(nameDb, e); err != nil {
		return err
	}

	return e.node.SetValues(newEntityValues(nameDb))
}

// NewEntity создаёт таблицу. links — цели связующих колонок связки m2m (FAQ 57): ровно две,
// связка сразу получает FK-колонки <цель>_id. Без целей pair — готовая связующая пара связки,
// колонки которой пишутся позже (Р4, №32); пусто и то и другое — обычная таблица. pkId, pk —
// строка PK (NewPkValues или правки черновика).
func NewEntity(service *Service, id uuid.UUID, nameDb string, links []string, pair []uuid.UUID, pkId uuid.UUID, pk AttributeValues) (*Entity, error) {
	m2m := len(links) > 0 || len(pair) > 0
	if len(links) > 0 && len(links) != LinkSlots {
		return nil, FieldErr("link_tables", "many-to-many table needs exactly %d tables", LinkSlots)
	}
	if err := service.checkEntityNameFree(nameDb, nil); err != nil {
		return nil, err
	}
	// цели связующих колонок проверяются до создания узла: ошибка не оставляет полусвязку
	for i, target := range links {
		v := AttributeValues{Type: typeconv.ColumnType{Name: typeconv.ColumnFk}, FkTable: target}
		if err := service.resolveFk(&v); err != nil {
			return nil, FieldErr(fmt.Sprintf("link_tables[%d]", i), "%s", err.Error())
		}
	}

	values := newEntityValues(nameDb)
	values[entityM2m] = typeconv.BoolToString(m2m)
	node, err := service.node.CreateChild("entity", id, values)
	if err != nil {
		return nil, err
	}

	entity := newEntity(node, service, []*Attribute{})
	if _, err := NewAttribute(entity, pkId, pk); err != nil {
		return nil, err
	}
	if len(links) == 0 && len(pair) > 0 {
		entity.pair = stdslices.Clone(pair)
	}
	for _, target := range links {
		attr, err := entity.newLink(target)
		if err != nil {
			return nil, err
		}
		entity.pair = append(entity.pair, attr.Id())
	}

	return entity, nil
}

// newLink — связующая колонка связки: FK на target с автоименем <target>_<pk цели>; занятое
// (самоссылка, ручное имя связи) — со следующим номером: user_id, user_id_2 (№3, FkName).
func (e *Entity) newLink(target string) (*Attribute, error) {
	v := AttributeValues{Type: typeconv.ColumnType{Name: typeconv.ColumnFk}, FkTable: target}
	if err := e.ResolveFk(&v); err != nil {
		return nil, err
	}
	taken, err := e.TakenColumnNames()
	if err != nil {
		return nil, err
	}
	v.NameDb = FkName(target, v.FkColumn, taken)

	return NewAttribute(e, uuid.New(), v)
}

func newEntity(node *maker.Node, service *Service, attributes []*Attribute) *Entity {
	entity := &Entity{node: node, service: service, attributes: attributes}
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
			return NameTaken("name", "table '%s' already exists", e.Name())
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

// links — записанные связующие колонки таблицы в порядке файла (колонки читаются из файла).
func (e *Entity) links() ([]*Attribute, error) {
	if _, err := e.Attributes(); err != nil {
		return nil, err
	}

	return e.Links(), nil
}

// Links — колонки связующей пары в порядке файла (FAQ 3, 7, 9, 17): явная пара, иначе правило №9;
// пары нет — пусто. Признак связки (M2m) не проверяется.
func (e *Entity) Links() []*Attribute {
	ids := e.pair
	if ids == nil {
		if pair, ok := defaultLinkPair(e.relTable()); ok {
			ids = pair[:]
		}
	}

	return e.attributesByIds(ids)
}

// attributesByIds — прочитанные колонки с ids в порядке файла.
func (e *Entity) attributesByIds(ids []uuid.UUID) []*Attribute {
	var out []*Attribute
	for _, a := range e.attributes {
		if stdslices.Contains(ids, a.Id()) {
			out = append(out, a)
		}
	}

	return out
}

// SetLinks — признак связки и связующая пара (EntityUpdate, FAQ 2, 4, 11, 13, 18). m2m=false снимает
// связку: явная пара сбрасывается, при выключенном PK — 409. m2m=true: columns — новая пара, пусто —
// пара не меняется (при включении — правило №9). changed — связующая пара сменилась.
func (e *Entity) SetLinks(m2m bool, columns []uuid.UUID) (changed bool, err error) {
	if _, err := e.Attributes(); err != nil {
		return false, err
	}
	if !m2m {
		return false, e.unsetM2m()
	}
	if len(columns) > 0 {
		if changed, err = e.setPair(columns); err != nil {
			return false, err
		}
	} else if !e.M2m() && e.pair == nil {
		// включение — пара по правилу №9 фиксируется: новая FK-колонка её не сменит
		if pair, ok := defaultLinkPair(e.relTable()); ok {
			e.pair = pair[:]
		}
	}

	return changed, e.node.SetValues(map[string]string{entityM2m: typeconv.BoolToString(true)})
}

// unsetM2m снимает признак связки; при выключенном PK — 409 (ключ составной из связующих, FAQ 4).
func (e *Entity) unsetM2m() error {
	disabled, err := e.PkDisabled()
	if err != nil {
		return err
	}
	if disabled {
		return FieldErr("m2m", "many-to-many of table '%s' can't be removed while its primary key is disabled", e.NameDb())
	}
	e.pair = nil

	return e.node.SetValues(map[string]string{entityM2m: typeconv.BoolToString(false)})
}

// setPair задаёт связующую пару из колонок columns: FK-колонки этой таблицы с FK-таблицей, разные
// (400). При выключенном PK ,pk переходит на новую пару (FAQ 11). Шаблон без связей при включённом
// PK хранит только пару правила №9 (409). false — пара та же.
func (e *Entity) setPair(columns []uuid.UUID) (bool, error) {
	t := e.relTable()
	for _, id := range columns {
		i := stdslices.IndexFunc(t.Columns, func(c RelColumn) bool { return c.Id == id })
		if i < 0 || t.Columns[i].FkTable == "" {
			return false, FieldErr("link_columns", "'%s' is not a foreign key column of table '%s'", id, e.NameDb())
		}
	}
	pair, ok := filePairOf(t, columns...)
	if !ok {
		return false, FieldErr("link_columns", "needs %d different columns", LinkSlots)
	}
	old := e.Links()
	if len(old) == LinkSlots && old[0].Id() == pair[0] && old[1].Id() == pair[1] {
		return false, nil
	}
	disabled, err := e.PkDisabled()
	if err != nil {
		return false, err
	}
	if disabled {
		if err := setPrimaryKey(old, false); err != nil {
			return false, err
		}
		if err := setPrimaryKey(e.attributesByIds(pair[:]), true); err != nil {
			return false, err
		}
	} else if def, ok := defaultLinkPair(t); !e.hasRelations() && (!ok || def != pair) {
		return false, FieldErr("link_columns", "template of table '%s' has no relations to keep the chosen link columns", e.NameDb())
	}
	e.pair = pair[:]

	return true, nil
}

// FixPair фиксирует связующую пару связки, выведенную по правилу №9: разрыв или удаление колонок
// её не сменит. Пары нет — фиксируется её отсутствие.
func (e *Entity) FixPair() error {
	if !e.M2m() || e.pair != nil {
		return nil
	}
	links, err := e.links()
	if err != nil {
		return err
	}
	e.pair = []uuid.UUID{}
	for _, a := range links {
		e.pair = append(e.pair, a.Id())
	}

	return nil
}

// ResetM2mNames убирает из names ручные имена обеих m2m-сторон связки: после смены пары у сторон
// другая цель или другая сторона.
func (e *Entity) ResetM2mNames(names RelationNames) {
	delete(names, RelationKey{e.Id(), SideFirst})
	delete(names, RelationKey{e.Id(), SideSecond})
}

// relTable — таблица для вывода связей и связующей пары: прочитанные колонки без признака Link.
func (e *Entity) relTable() RelTable {
	t := RelTable{Id: e.Id(), Name: e.NameDb(), M2m: e.M2m(), Columns: make([]RelColumn, 0, len(e.attributes))}
	for _, a := range e.attributes {
		t.Columns = append(t.Columns, RelColumn{
			Id: a.Id(), Name: a.NameDb(), FkTable: a.FkTable(), FkColumn: a.FkColumn(),
			Unique: a.Unique(), Pk: a.PrimaryKey(),
		})
	}

	return t
}

// readLinkPair — явная пара связки из файлов сервиса files (linkPair); не связка — пары нет.
// Разорванная пара (pairBroken, Р7) хранится явно пустой: иначе Links снова угадает её по двум FK.
func (e *Entity) readLinkPair(files map[string][]fileRelation) error {
	if !e.M2m() {
		return nil
	}
	if _, err := e.Attributes(); err != nil {
		return err
	}
	t := e.relTable()
	if pair, ok := linkPair(t, files); ok {
		e.pair = pair[:]
	} else if pairBroken(t, files) {
		e.pair = []uuid.UUID{}
	}

	return nil
}

// CheckDisablePk — PK связки можно выключить: обе связующие колонки на месте и с целью (№6:
// колонка пары бывает и без цели). Ссылки на связку разбирает список (DisablePkLinks, TASK п. 5).
func (e *Entity) CheckDisablePk() error {
	links, err := e.links()
	if err != nil {
		return err
	}
	if len(links) != LinkSlots || stdslices.ContainsFunc(links, func(a *Attribute) bool { return a.FkTable() == "" }) {
		return FieldErr("primary_key", "primary key of table '%s' can be disabled only when both link columns are set", e.NameDb())
	}

	return nil
}

// DisablePk выключает PK связки (FAQ 29): строка PK удаляется из файла, обе связующие колонки
// получают ,pk. Ошибка поля primary_key — не прошла CheckDisablePk.
func (e *Entity) DisablePk(pk *Attribute) error {
	if err := e.CheckDisablePk(); err != nil {
		return err
	}
	links, err := e.links()
	if err != nil {
		return err
	}
	if err := pk.node.Delete(); err != nil {
		return err
	}
	e.attributes = slices.Delete(e.attributes, pk)
	// пару по правилу №9 фиксирует ,pk: новая FK-колонка её не сменит
	e.pair = []uuid.UUID{links[0].Id(), links[1].Id()}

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
