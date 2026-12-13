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
	// pair — связующая пара (id колонок): прочитанная из файлов в Service.Entities или выбранная
	// пользователем; пусто — пара не выбрана. Колонка пары может остаться без цели (№6).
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

// NewEntity создаёт обычную таблицу; связкой m2m её делает SetLinks. pkId, pk — строка PK
// (NewPkValues или правки черновика).
func NewEntity(service *Service, id uuid.UUID, nameDb string, pkId uuid.UUID, pk AttributeValues) (*Entity, error) {
	if err := service.checkEntityNameFree(nameDb, nil); err != nil {
		return nil, err
	}

	values := newEntityValues(nameDb)
	values[entityM2m] = typeconv.BoolToString(false)
	node, err := service.node.CreateChild("entity", id, values)
	if err != nil {
		return nil, err
	}

	entity := newEntity(node, service, []*Attribute{})
	if _, err := NewAttribute(entity, pkId, pk); err != nil {
		return nil, err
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

// Links — колонки связующей пары в порядке файла (FAQ 3, 7, 17); пара не выбрана — пусто.
// Признак связки (M2m) не проверяется.
func (e *Entity) Links() []*Attribute { return e.attributesByIds(e.pair) }

// LinkIds — id колонок связующей пары в порядке выбора; после чтения из файлов — в порядке файла.
func (e *Entity) LinkIds() []uuid.UUID {
	var out []uuid.UUID
	for _, id := range e.pair {
		if stdslices.ContainsFunc(e.attributes, func(a *Attribute) bool { return a.Id() == id }) {
			out = append(out, id)
		}
	}

	return out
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
// связку и сбрасывает пару. m2m=true: пара — колонки columns и новые FK-колонки на таблицы tables;
// обе пусты — пара не меняется, при включении её нет, пока не выберет пользователь.
// changed — связующая пара сменилась.
func (e *Entity) SetLinks(m2m bool, columns []uuid.UUID, tables []string) (changed bool, err error) {
	if _, err := e.Attributes(); err != nil {
		return false, err
	}
	if !m2m {
		e.pair = nil
	} else if len(columns)+len(tables) > 0 {
		if changed, err = e.setPair(columns, tables); err != nil {
			return false, err
		}
	}

	return changed, e.node.SetValues(map[string]string{entityM2m: typeconv.BoolToString(m2m)})
}

// setPair задаёт связующую пару: FK-колонки columns этой таблицы и новые FK-колонки на таблицы
// tables. Проверки — до создания колонок. false — пара та же.
func (e *Entity) setPair(columns []uuid.UUID, tables []string) (bool, error) {
	if err := e.checkPair(columns, tables); err != nil {
		return false, err
	}
	ids := stdslices.Clone(columns)
	for _, target := range tables {
		a, err := e.newLink(target)
		if err != nil {
			return false, err
		}
		ids = append(ids, a.Id())
	}
	old := e.Links()
	e.pair = ids
	now := e.Links()

	return !stdslices.Equal(old, now), nil
}

// checkPair — пара из двух разных мест: FK-колонки этой таблицы с FK-таблицей и таблицы сервиса
// с PK. Шаблон без связей хранит только пару правила №9: других FK-колонок у таблицы нет.
func (e *Entity) checkPair(columns []uuid.UUID, tables []string) error {
	fks := 0
	for _, a := range e.attributes {
		if a.FkTable() != "" {
			fks++
		}
	}
	for _, id := range columns {
		if !stdslices.ContainsFunc(e.attributes, func(a *Attribute) bool { return a.Id() == id && a.FkTable() != "" }) {
			return FieldErr("link_columns", "'%s' is not a foreign key column of table '%s'", id, e.NameDb())
		}
	}
	if len(columns)+len(tables) != LinkSlots || len(columns) == LinkSlots && columns[0] == columns[1] {
		return FieldErr("link_columns", "needs %d different columns", LinkSlots)
	}
	if err := e.service.CheckLinkTables(tables); err != nil {
		return err
	}
	if !e.hasRelations() && fks+len(tables) != LinkSlots {
		return FieldErr("link_columns", "template of table '%s' has no relations to keep the chosen link columns", e.NameDb())
	}

	return nil
}

// CheckLinkTables — на каждую из таблиц tables можно создать связующую FK-колонку.
func (s *Service) CheckLinkTables(tables []string) error {
	for i, target := range tables {
		v := AttributeValues{Type: typeconv.ColumnType{Name: typeconv.ColumnFk}, FkTable: target}
		if err := s.resolveFk(&v); err != nil {
			return FieldErr(fmt.Sprintf("link_tables[%d]", i), "%s", err.Error())
		}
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
			Unique: a.Unique(),
		})
	}

	return t
}

// readLinkPair — связующая пара связки из файлов сервиса files (linkPair); не связка — пары нет.
func (e *Entity) readLinkPair(files map[string][]fileRelation) error {
	if !e.M2m() {
		return nil
	}
	if _, err := e.Attributes(); err != nil {
		return err
	}
	if pair, ok := linkPair(e.relTable(), files); ok {
		e.pair = pair[:]
	}

	return nil
}
