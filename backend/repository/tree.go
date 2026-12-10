package repository

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

// Tree — всё дерево для GET /api/tree (FAQ 25): модели с подмешанными черновиками.
type Tree struct {
	// Templates — наборы, в которых можно создать сервис (без фиксированных, FAQ 19)
	Templates []string
	Services  []*ServiceNode
}

type ServiceNode struct {
	Service *models.Service
	// Template — имя набора шаблонов
	Template string
	// Name — имя сервиса в kebab-case (FAQ 37)
	Name        string
	Fixed       bool
	DefaultName bool
	Entities    []*EntityNode
	Controllers []*ControllerNode
	// Migration — текущая (незафиксированная) миграция; nil — нет
	Migration *models.Migration
}

type EntityNode struct {
	Entity      *models.Entity
	DefaultName bool
	Attributes  []*AttributeNode
	// Relations — связи таблицы (FAQ 36), в том числе без имени
	Relations []*RelationNode
}

// RelationNode — связь таблицы; Missing — [name], пока имя пусто (FAQ 45).
type RelationNode struct {
	Id       uuid.UUID
	Relation models.Relation
	Missing  []string
}

type AttributeNode struct {
	Id      uuid.UUID
	Values  models.AttributeValues
	Draft   bool
	Missing []string
	// Error — тип в файле не разобран (неизвестный type_db)
	Error       string
	DefaultName bool
}

type ControllerNode struct {
	Controller  *models.Controller
	DefaultName bool
	Endpoints   []*EndpointNode
	Dtos        []*DtoNode
}

type EndpointNode struct {
	Id          uuid.UUID
	Values      models.EndpointValues
	FullPath    string
	Draft       bool
	Missing     []string
	DefaultName bool
	Request     []*FieldNode
	Response    []*FieldNode
}

type DtoNode struct {
	Dto         *models.Dto
	DefaultName bool
	Fields      []*FieldNode
}

type FieldNode struct {
	Id      uuid.UUID
	Values  models.FieldValues
	Draft   bool
	Missing []string
	// Error — тип поля в коде не распознан (значения без типа)
	Error       string
	DefaultName bool
}

// treeBuilder собирает дерево и запоминает живых родителей черновиков.
type treeBuilder struct {
	r     *Repository
	alive map[uuid.UUID]bool
}

// Tree обходит все наборы, регистрирует модели в репозитории, подмешивает
// черновики (в конце своего списка) и отбрасывает черновики без родителя.
// Сервисы, таблицы, контроллеры, DTO-типы — по имени; колонки, endpoint, поля — в порядке кода (FAQ 21).
func (r *Repository) Tree() (*Tree, error) {
	b := &treeBuilder{r, map[uuid.UUID]bool{}}
	tree := &Tree{Templates: []string{}, Services: []*ServiceNode{}}

	for _, root := range r.roots {
		if !root.Fixed() {
			tree.Templates = append(tree.Templates, root.Name())
		}

		services, err := root.Services()
		if err != nil {
			return nil, err
		}
		for _, s := range services {
			node, err := b.service(root, s)
			if err != nil {
				return nil, err
			}
			tree.Services = append(tree.Services, node)
		}
	}
	sortByName(tree.Services, func(n *ServiceNode) string { return n.Name })

	r.attrDrafts.keepParents(b.alive)
	r.endpointDrafts.keepParents(b.alive)
	r.fieldDrafts.keepParents(b.alive)
	// все модели прочитаны: пути, не нашедшие узла, больше не нужны
	r.forgetDefaultPaths()

	return tree, nil
}

func (b *treeBuilder) service(root *models.Root, s *models.Service) (*ServiceNode, error) {
	b.r.CreateService(s)
	node := &ServiceNode{
		Service: s, Template: root.Name(), Name: strcase.ToKebab(s.Name()), Fixed: root.Fixed(),
		DefaultName: b.r.DefaultName(s.Id()), Entities: []*EntityNode{}, Controllers: []*ControllerNode{},
		Migration: b.r.Migration(s.Id()),
	}

	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}
	for _, e := range entities {
		entity, err := b.entity(e)
		if err != nil {
			return nil, err
		}
		node.Entities = append(node.Entities, entity)
	}
	sortByName(node.Entities, func(n *EntityNode) string { return n.Entity.Name() })

	rels, err := s.ServiceRelations()
	if err != nil {
		return nil, err
	}
	for _, e := range node.Entities {
		e.Relations = relationNodes(s, rels, e.Entity.NameDb())
	}

	controllers, err := s.Controllers()
	if err != nil {
		return nil, err
	}
	for _, c := range controllers {
		controller, err := b.controller(c)
		if err != nil {
			return nil, err
		}
		node.Controllers = append(node.Controllers, controller)
	}
	sortByName(node.Controllers, func(n *ControllerNode) string { return n.Controller.Name() })

	return node, nil
}

func (b *treeBuilder) entity(e *models.Entity) (*EntityNode, error) {
	b.r.CreateEntity(e)
	b.alive[e.Id()] = true

	attrs, err := e.Attributes()
	if err != nil {
		return nil, err
	}

	node := &EntityNode{e, b.r.DefaultName(e.Id()), []*AttributeNode{}, []*RelationNode{}}
	for _, a := range attrs {
		b.r.CreateAttribute(a)
		if d := b.r.attrDrafts.find(a.Id()); d != nil {
			// черновик поверх записанной колонки показывается вместо неё (FAQ 44)
			node.Attributes = append(node.Attributes, &AttributeNode{d.Id, d.Values, true, d.Values.Missing(), "", b.r.DefaultName(d.Id)})
			continue
		}
		node.Attributes = append(node.Attributes, b.r.newAttributeNode(a))
	}
	for _, d := range b.r.attrDrafts.children(e.Id()) {
		if _, written := b.r.attributes[d.Id]; written {
			continue
		}
		node.Attributes = append(node.Attributes, &AttributeNode{d.Id, d.Values, true, d.Values.Missing(), "", b.r.DefaultName(d.Id)})
	}
	pk, err := b.r.virtualPkRowNode(e)
	if err != nil {
		return nil, err
	}
	if pk != nil {
		node.Attributes = append(node.Attributes, pk)
	}
	// строка PK первой, в том числе выключенная строка PK связки (FAQ 2, 40)
	slices.SortStableFunc(node.Attributes, func(x, y *AttributeNode) int {
		return boolOrder(y.Values.PkRow) - boolOrder(x.Values.PkRow)
	})

	return node, nil
}

func (b *treeBuilder) controller(c *models.Controller) (*ControllerNode, error) {
	b.r.CreateController(c)
	b.alive[c.Id()] = true

	endpoints, err := c.Endpoints()
	if err != nil {
		return nil, err
	}

	node := &ControllerNode{c, b.r.DefaultName(c.Id()), []*EndpointNode{}, []*DtoNode{}}
	for _, e := range endpoints {
		endpoint, err := b.endpoint(e)
		if err != nil {
			return nil, err
		}
		node.Endpoints = append(node.Endpoints, endpoint)
	}
	for _, d := range b.r.endpointDrafts.children(c.Id()) {
		b.alive[d.Id] = true
		node.Endpoints = append(node.Endpoints, &EndpointNode{
			d.Id, d.Values, c.Path() + d.Values.Path, true, d.Values.Missing(), b.r.DefaultName(d.Id),
			b.draftFields([]*FieldNode{}, d.Id, models.PartRequest),
			b.draftFields([]*FieldNode{}, d.Id, models.PartResponse),
		})
	}

	dtos, err := c.Dtos()
	if err != nil {
		return nil, err
	}
	for _, d := range dtos {
		b.r.CreateDto(d)
		fields, err := b.fields(d.Id(), d.Fields, models.PartDto)
		if err != nil {
			return nil, err
		}
		node.Dtos = append(node.Dtos, &DtoNode{d, b.r.DefaultName(d.Id()), fields})
	}
	sortByName(node.Dtos, func(n *DtoNode) string { return n.Dto.Name() })

	return node, nil
}

func (b *treeBuilder) endpoint(e *models.Endpoint) (*EndpointNode, error) {
	b.r.CreateEndpoint(e)

	request, err := b.fields(e.Id(), e.Request, models.PartRequest)
	if err != nil {
		return nil, err
	}
	response, err := b.fields(e.Id(), e.Response, models.PartResponse)
	if err != nil {
		return nil, err
	}

	return &EndpointNode{e.Id(), e.Values(), e.FullPath(), false, []string{}, b.r.DefaultName(e.Id()), request, response}, nil
}

// fields — поля части родителя (endpoint или DTO-тип) и черновики этой части.
func (b *treeBuilder) fields(parentId uuid.UUID, list func() ([]*models.Field, error), part models.Part) ([]*FieldNode, error) {
	b.alive[parentId] = true

	fields, err := list()
	if err != nil {
		return nil, err
	}

	out := []*FieldNode{}
	for _, f := range fields {
		b.r.CreateField(f)
		node := &FieldNode{Id: f.Id(), Missing: []string{}, DefaultName: b.r.DefaultName(f.Id())}
		node.Values, err = f.Values()
		if err != nil {
			node.Error = err.Error()
		}
		out = append(out, node)
	}

	return b.draftFields(out, parentId, part), nil
}

// draftFields дописывает к out черновики полей части родителя в порядке создания.
func (b *treeBuilder) draftFields(out []*FieldNode, parentId uuid.UUID, part models.Part) []*FieldNode {
	for _, d := range b.r.fieldDrafts.children(parentId) {
		if d.Values.Part == part {
			out = append(out, &FieldNode{d.Id, d.Values, true, d.Values.Missing(), "", b.r.DefaultName(d.Id)})
		}
	}

	return out
}

// relationNodes — связи таблицы table из связей сервиса rels.
func relationNodes(s *models.Service, rels []models.Relation, table string) []*RelationNode {
	out := []*RelationNode{}
	for _, rel := range rels {
		if rel.Table != table {
			continue
		}
		n := &RelationNode{Id: s.RelationId(rel), Relation: rel, Missing: []string{}}
		if rel.Name == "" {
			n.Missing = []string{"name"}
		}
		out = append(out, n)
	}

	return out
}

// sortByName — по имени в kebab-case, как имена в файловой системе.
func sortByName[T any](items []T, name func(T) string) {
	slices.SortStableFunc(items, func(a, b T) int {
		return strings.Compare(strcase.ToKebab(name(a)), strcase.ToKebab(name(b)))
	})
}

func (r *Repository) newAttributeNode(a *models.Attribute) *AttributeNode {
	n := &AttributeNode{Id: a.Id(), Values: a.Values(), Missing: []string{}, DefaultName: r.DefaultName(a.Id())}
	if _, err := a.Column(); err != nil {
		n.Error = err.Error()
	}

	return n
}

func boolOrder(b bool) int {
	if b {
		return 1
	}
	return 0
}
