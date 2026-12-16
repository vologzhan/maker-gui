package repository

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/models"
)

// Tree — всё дерево для GET /api/tree (FAQ 25): эффективные значения узлов (черновик поверх
// диска) и черновики всех видов, у каждого узла — ошибки (FAQ 5, 19).
type Tree struct {
	// Templates — наборы, в которых можно создать сервис (без фиксированных, FAQ 19)
	Templates []string
	Services  []*ServiceNode
}

// Node — общее у узлов дерева: id, эффективные значения, есть ли незаписанные значения, ошибки.
// Saved — значения на диске, без учёта черновика; nil — узел не записан. Source — узел источника, которому
// соответствует узел клиента; uuid.Nil — не найден или узел не в клиенте.
type Node[V models.DraftValues] struct {
	Id     uuid.UUID
	Values V
	Draft  bool
	Errors models.FieldErrors
	Saved  *V
	Source uuid.UUID
}

type ServiceNode struct {
	Node[models.ServiceValues]
	Fixed     bool
	Caps      models.ServiceCaps
	HasDocker bool
	// Migration — текущая (незафиксированная) миграция; nil — нет
	Migration   *models.Migration
	Entities    []*EntityNode
	Controllers []*ControllerNode
	// Requests и Responses — файлы Dto разделов
	Requests  []*DtoFileNode
	Responses []*DtoFileNode
	Clients   []*ClientNode
}

// ClientNode — клиент сервиса; Request и Response — по одному файлу. Stale — расхождения с источником.
type ClientNode struct {
	Node[models.ClientValues]
	Stale     []models.Stale
	Endpoints []*EndpointNode
	Requests  []*DtoFileNode
	Responses []*DtoFileNode
}

type EntityNode struct {
	Node[models.EntityValues]
	Attributes []*AttributeNode
	// Relations — связи таблицы (FAQ 36), в том числе без имени
	Relations []*RelationNode
}

// RelationNode — связь таблицы; Errors — name required, пока имя пусто (FAQ 45).
type RelationNode struct {
	Id       uuid.UUID
	Relation models.Relation
	Errors   models.FieldErrors
}

type AttributeNode = Node[models.AttributeValues]

type ControllerNode struct {
	Node[models.ControllerValues]
	Endpoints []*EndpointNode
}

// EndpointNode — endpoint; Request и Response в значениях — id Dto.
type EndpointNode struct {
	Node[models.EndpointValues]
	FullPath string
}

// DtoFileNode — файл Dto; у файла черновика контроллера имя уже выведено из контроллера.
type DtoFileNode struct {
	Node[models.DtoFileValues]
	Dtos []*DtoNode
}

// DtoNode — Dto в том файле, где он есть или куда его переносит черновик.
type DtoNode struct {
	Node[models.DtoValues]
	Fields []*FieldNode
}

type FieldNode = Node[models.FieldValues]

// treeBuilder собирает дерево из зарегистрированных моделей и черновиков.
type treeBuilder struct {
	r *Repositories
}

// Tree регистрирует модели всех наборов в репозитории, отбрасывает потерянные черновики и
// черновики без родителя и собирает дерево; черновики — в конце своего списка.
// Сервисы, таблицы, контроллеры, файлы, Dto — по имени; колонки, endpoint, поля — в порядке кода (FAQ 21).
func (r *Repositories) Tree() (*Tree, error) {
	alive, err := r.register()
	if err != nil {
		return nil, err
	}
	// все модели прочитаны: ссылки, не нашедшие узла, теряют черновики
	r.loseUnresolvedLinks()
	r.keepLiveDrafts(alive)

	b := &treeBuilder{r}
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
	sortByName(tree.Services, func(n *ServiceNode) string { return n.Values.Name })

	for _, d := range r.serviceDrafts.items {
		if _, written := r.services[d.Id]; written {
			continue
		}
		node, err := b.serviceDraft(d)
		if err != nil {
			return nil, err
		}
		tree.Services = append(tree.Services, node)
	}

	return tree, nil
}

// register регистрирует прочитанные модели всех наборов (после перечитывания — с новыми id,
// ссылки черновиков переносятся при регистрации); возвращает id узлов, у которых бывают дети.
func (r *Repositories) register() (map[uuid.UUID]bool, error) {
	alive := map[uuid.UUID]bool{}
	for _, root := range r.roots {
		services, err := root.Services()
		if err != nil {
			return nil, err
		}
		for _, s := range services {
			r.CreateService(s)
			alive[s.Id()] = true
			if err := r.registerEntities(s, alive); err != nil {
				return nil, err
			}
			if err := r.registerControllers(s, alive); err != nil {
				return nil, err
			}
			if err := r.registerDtos(s, alive); err != nil {
				return nil, err
			}
			if err := r.registerClients(s, alive); err != nil {
				return nil, err
			}
		}
	}
	return alive, nil
}

func (r *Repositories) registerEntities(s *models.Service, alive map[uuid.UUID]bool) error {
	entities, err := s.Entities()
	if err != nil {
		return err
	}
	for _, e := range entities {
		r.CreateEntity(e)
		alive[e.Id()] = true
		attrs, err := e.Attributes()
		if err != nil {
			return err
		}
		for _, a := range attrs {
			r.CreateAttribute(a)
		}
	}
	return nil
}

func (r *Repositories) registerControllers(s *models.Service, alive map[uuid.UUID]bool) error {
	controllers, err := s.Controllers()
	if err != nil {
		return err
	}
	for _, c := range controllers {
		r.CreateController(c)
		alive[c.Id()] = true
		endpoints, err := c.Endpoints()
		if err != nil {
			return err
		}
		for _, e := range endpoints {
			r.CreateEndpoint(e)
			alive[e.Id()] = true
		}
	}
	return nil
}

func (r *Repositories) registerDtos(a models.ApiArea, alive map[uuid.UUID]bool) error {
	for _, section := range models.Sections {
		files, err := a.DtoFiles(section)
		if err != nil {
			return err
		}
		for _, f := range files {
			r.CreateDtoFile(f)
			alive[f.Id()] = true
		}
		dtos, err := a.Dtos(section)
		if err != nil {
			return err
		}
		for _, d := range dtos {
			r.CreateDto(d)
			alive[d.Id()] = true
			fields, err := d.Fields()
			if err != nil {
				return err
			}
			for _, f := range fields {
				r.CreateField(f)
			}
		}
	}
	return nil
}

func (b *treeBuilder) service(root *models.Root, s *models.Service) (*ServiceNode, error) {
	v := models.ServiceValues{Template: root.Name(), Name: strcase.ToKebab(s.Name())}
	node := &ServiceNode{
		Node: effective(&b.r.serviceDrafts, s.Id(), v), Fixed: root.Fixed(), Caps: root.ServiceCaps(),
		HasDocker: models.HasCompose(s.Dir()), Migration: b.r.Migration(s.Id()),
		Entities: []*EntityNode{}, Controllers: []*ControllerNode{},
	}
	node.Caps.Api, node.Caps.Clients = s.HasApi(), s.HasClients()
	node.Values.Template = root.Name()
	if err := node.check(b.r.ServiceErrors(node.Id, node.Values)); err != nil {
		return nil, err
	}

	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}
	rels, err := s.ServiceRelations()
	if err != nil {
		return nil, err
	}
	for _, e := range entities {
		entity, err := b.entity(s, e, rels)
		if err != nil {
			return nil, err
		}
		node.Entities = append(node.Entities, entity)
	}
	sortByName(node.Entities, func(n *EntityNode) string { return n.Values.Name })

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
	sortByName(node.Controllers, func(n *ControllerNode) string { return n.Values.Name })

	if node.Clients, err = b.clients(s); err != nil {
		return nil, err
	}

	return node, b.serviceChildDrafts(node)
}

// serviceDraft — незаписанный сервис: возможности — по шаблону набора, без миграции и docker.
func (b *treeBuilder) serviceDraft(d *Draft[models.ServiceValues]) (*ServiceNode, error) {
	root, err := b.r.Root(d.Values.Template)
	if err != nil {
		return nil, err
	}
	node := &ServiceNode{
		Node: draftNode(d), Caps: root.ServiceCaps(),
		Entities: []*EntityNode{}, Controllers: []*ControllerNode{},
	}
	if err := node.check(b.r.ServiceErrors(d.Id, d.Values)); err != nil {
		return nil, err
	}

	return node, b.serviceChildDrafts(node)
}

// serviceChildDrafts дописывает незаписанные таблицы, контроллеры и клиентов сервиса и собирает файлы Dto.
func (b *treeBuilder) serviceChildDrafts(node *ServiceNode) error {
	for _, d := range b.r.entityDrafts.children(node.Id) {
		if _, written := b.r.entities[d.Id]; written {
			continue
		}
		entity := &EntityNode{Node: draftNode(d), Attributes: []*AttributeNode{}, Relations: []*RelationNode{}}
		if err := entity.check(b.r.EntityErrors(node.Id, d.Id, d.Values)); err != nil {
			return err
		}
		entity.Values.LinkTables = b.r.linkTableNames(d.Values)
		if err := b.attributeDrafts(entity); err != nil {
			return err
		}
		node.Entities = append(node.Entities, entity)
	}
	if err := b.controllerDrafts(node); err != nil {
		return err
	}
	if err := b.clientDrafts(node); err != nil {
		return err
	}

	var err error
	if node.Requests, err = b.files(node.Id, models.SectionRequest); err != nil {
		return err
	}
	node.Responses, err = b.files(node.Id, models.SectionResponse)

	return err
}

// controllerDrafts дописывает незаписанные контроллеры сервиса.
func (b *treeBuilder) controllerDrafts(node *ServiceNode) error {
	for _, d := range b.r.controllerDrafts.children(node.Id) {
		if _, written := b.r.controllers[d.Id]; written {
			continue
		}
		controller := &ControllerNode{Node: draftNode(d), Endpoints: []*EndpointNode{}}
		if err := controller.check(b.r.ControllerErrors(node.Id, d.Id, d.Values)); err != nil {
			return err
		}
		var err error
		if controller.Endpoints, err = b.endpoints(d.Id, controller.fullPath); err != nil {
			return err
		}
		node.Controllers = append(node.Controllers, controller)
	}

	return nil
}

// files — файлы раздела области areaId с Dto: записанные по имени, затем черновики.
func (b *treeBuilder) files(areaId uuid.UUID, section models.Section) ([]*DtoFileNode, error) {
	out := []*DtoFileNode{}
	if area := b.r.area(areaId); area != nil {
		files, err := area.DtoFiles(section)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			disk := models.DtoFileValues{Section: section, Name: f.Name()}
			out = append(out, &DtoFileNode{Node: effective(&b.r.fileDrafts, f.Id(), disk)})
		}
		sortByName(out, func(n *DtoFileNode) string { return n.Values.Name })
	}
	for _, d := range b.r.fileDrafts.children(areaId) {
		if _, written := b.r.files[d.Id]; written || d.Values.Section != section {
			continue
		}
		out = append(out, &DtoFileNode{Node: draftNode(d)})
	}

	written, drafts, err := b.r.sectionDtos(areaId, section)
	if err != nil {
		return nil, err
	}
	for _, node := range out {
		if err := node.check(b.r.DtoFileErrors(areaId, node.Id, node.Values)); err != nil {
			return nil, err
		}
		node.Values.Name = b.r.fileDraftName(node.Values)
		if node.Dtos, err = b.dtos(node.Id, written, drafts); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// dtos — Dto файла fileId из Dto раздела: записанные по имени, затем черновики.
func (b *treeBuilder) dtos(fileId uuid.UUID, written []*models.Dto, drafts []*Draft[models.DtoValues]) ([]*DtoNode, error) {
	out := []*DtoNode{}
	for _, d := range written {
		if b.r.dtoFile(d.Id()) == fileId {
			out = append(out, &DtoNode{Node: effective(&b.r.dtoDrafts, d.Id(), models.DtoValues{Name: d.Name()})})
		}
	}
	sortByName(out, func(n *DtoNode) string { return n.Values.Name })
	for _, d := range drafts {
		if _, isWritten := b.r.dtos[d.Id]; !isWritten && d.ParentId == fileId {
			out = append(out, &DtoNode{Node: draftNode(d)})
		}
	}
	for _, node := range out {
		if err := node.check(b.r.DtoErrors(fileId, node.Id, node.Values)); err != nil {
			return nil, err
		}
		var err error
		if node.Fields, err = b.fields(node.Id); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (b *treeBuilder) entity(s *models.Service, e *models.Entity, rels []models.Relation) (*EntityNode, error) {
	attrs, err := e.Attributes()
	if err != nil {
		return nil, err
	}

	node := &EntityNode{
		Node:       effective(&b.r.entityDrafts, e.Id(), models.EntityValues{Name: e.Name(), M2m: e.M2m()}),
		Attributes: []*AttributeNode{},
		Relations:  relationNodes(s, rels, e.NameDb()),
	}
	if err := node.check(b.r.EntityErrors(s.Id(), e.Id(), node.Values)); err != nil {
		return nil, err
	}
	node.Values.LinkTables = b.r.linkTableNames(node.Values)
	// пара выбрана и записана — её порядок, как выбрал пользователь, а не как в файле
	if node.Values.M2m && len(node.Values.LinkColumns)+len(node.Values.LinkTables) == 0 {
		node.Values.LinkColumns = e.LinkIds()
	}
	for _, a := range attrs {
		attr, err := b.attribute(e.Id(), a)
		if err != nil {
			return nil, err
		}
		node.Attributes = append(node.Attributes, attr)
	}
	if err := b.attributeDrafts(node); err != nil {
		return nil, err
	}
	// строка PK первой (FAQ 2)
	slices.SortStableFunc(node.Attributes, func(x, y *AttributeNode) int {
		return boolOrder(y.Values.PkRow) - boolOrder(x.Values.PkRow)
	})

	return node, nil
}

// attribute — записанная колонка; черновик поверх неё показывается вместо неё (FAQ 44), роли —
// колонки: после смены связующей пары сохранённые в черновике устарели бы. Неразобранный тип
// из файла — ошибка поля type (Р4).
func (b *treeBuilder) attribute(entityId uuid.UUID, a *models.Attribute) (*AttributeNode, error) {
	cur := a.Values()
	node := effective(&b.r.attrDrafts, a.Id(), cur)
	node.Values.Link, node.Values.PkRow = cur.Link, cur.PkRow
	errs, err := b.r.AttributeErrors(entityId, a.Id(), node.Values)
	if err != nil {
		return nil, err
	}
	if _, colErr := a.Column(); colErr != nil && !node.Draft {
		errs = typeError(errs, colErr)
	}
	node.addErrors(errs)
	node.Values.FkTable = b.r.entityRefName(node.Values.FkTable)
	node.Values.Ek.Table = b.r.entityRefName(node.Values.Ek.Table)

	return &node, nil
}

// attributeDrafts дописывает незаписанные колонки таблицы в порядке создания.
func (b *treeBuilder) attributeDrafts(entity *EntityNode) error {
	for _, d := range b.r.attrDrafts.children(entity.Id) {
		if _, written := b.r.attributes[d.Id]; written {
			continue
		}
		node := ptr(draftNode(d))
		if err := node.check(b.r.AttributeErrors(entity.Id, d.Id, d.Values)); err != nil {
			return err
		}
		node.Values.FkTable = b.r.entityRefName(node.Values.FkTable)
		node.Values.Ek.Table = b.r.entityRefName(node.Values.Ek.Table)
		entity.Attributes = append(entity.Attributes, node)
	}
	return nil
}

func (b *treeBuilder) controller(c *models.Controller) (*ControllerNode, error) {
	node := &ControllerNode{
		Node:      effective(&b.r.controllerDrafts, c.Id(), models.ControllerValues{Name: c.Name(), Path: c.Path()}),
		Endpoints: []*EndpointNode{},
	}
	if err := node.check(b.r.ControllerErrors(c.Service().Id(), c.Id(), node.Values)); err != nil {
		return nil, err
	}

	var err error
	node.Endpoints, err = b.endpoints(c.Id(), node.fullPath)

	return node, err
}

// endpoints — записанные endpoint контроллера или ручного клиента ownerId, затем черновики. fullPath —
// полный адрес по пути из черновика.
func (b *treeBuilder) endpoints(ownerId uuid.UUID, fullPath func(string) string) ([]*EndpointNode, error) {
	written, err := b.r.ownedEndpoints(ownerId)
	if err != nil {
		return nil, err
	}
	out := make([]*EndpointNode, 0, len(written))
	for _, e := range written {
		// неизвестные типы — ошибки полей, их добавляет EndpointErrors
		disk, err := e.Values()
		if _, err := fieldErrors(err); err != nil {
			return nil, err
		}
		node := &EndpointNode{Node: effective(&b.r.endpointDrafts, e.Id(), disk), FullPath: e.FullPath()}
		if node.Draft {
			node.FullPath = fullPath(node.Values.Path)
		}
		out = append(out, node)
	}
	for _, d := range b.r.endpointDrafts.children(ownerId) {
		if _, isWritten := b.r.endpoints[d.Id]; !isWritten {
			out = append(out, &EndpointNode{Node: draftNode(d), FullPath: fullPath(d.Values.Path)})
		}
	}
	for _, node := range out {
		if err := node.check(b.r.EndpointErrors(ownerId, node.Id, node.Values)); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// fullPath — полный путь endpoint с путём path в контроллере (путь контроллера по умолчанию — от имени).
func (n *ControllerNode) fullPath(path string) string {
	return models.ControllerPathOrDefault(n.Values.Name, n.Values.Path) + path
}

// fields — поля Dto dtoId в порядке кода, затем черновики в порядке создания.
func (b *treeBuilder) fields(dtoId uuid.UUID) ([]*FieldNode, error) {
	out := []*FieldNode{}
	if d, ok := b.r.dtos[dtoId]; ok {
		fields, err := d.Fields()
		if err != nil {
			return nil, err
		}
		for _, f := range fields {
			disk, typeErr := f.Values()
			node := effective(&b.r.fieldDrafts, f.Id(), disk)
			errs, err := b.r.FieldErrorsOf(dtoId, f.Id(), node.Values)
			if err != nil {
				return nil, err
			}
			if typeErr != nil && !node.Draft {
				errs = typeError(errs, typeErr)
			}
			node.addErrors(errs)
			out = append(out, &node)
		}
	}
	for _, d := range b.r.fieldDrafts.children(dtoId) {
		if _, written := b.r.fields[d.Id]; written {
			continue
		}
		node := ptr(draftNode(d))
		if err := node.check(b.r.FieldErrorsOf(dtoId, d.Id, d.Values)); err != nil {
			return nil, err
		}
		out = append(out, node)
	}

	return out, nil
}

func ptr[T any](v T) *T { return &v }

// effective — узел с id: значения черновика, если он есть, иначе значения с диска.
func effective[V models.DraftValues](store *drafts[V], id uuid.UUID, disk V) Node[V] {
	if d := store.find(id); d != nil {
		node := draftNode(d)
		node.Saved = &disk
		return node
	}
	return diskNode(id, disk)
}

// diskNode — записанный узел без черновика.
func diskNode[V models.DraftValues](id uuid.UUID, disk V) Node[V] {
	return Node[V]{Id: id, Values: disk, Errors: models.FieldErrors{}, Saved: &disk}
}

// draftNode — узел со значениями черновика и ошибками его последней записи.
func draftNode[V models.DraftValues](d *Draft[V]) Node[V] {
	return Node[V]{Id: d.Id, Values: d.Values, Draft: true, Errors: slices.Clone(d.WriteErrors)}
}

// check записывает ошибки узла перед ошибками записи (пустой список, а не nil) или
// возвращает ошибку их сборки.
func (n *Node[V]) check(errs models.FieldErrors, err error) error {
	n.addErrors(errs)
	return err
}

// addErrors записывает ошибки узла перед ошибками записи.
func (n *Node[V]) addErrors(errs models.FieldErrors) {
	n.Errors = append(append(models.FieldErrors{}, errs...), n.Errors...)
}

// typeError заменяет ошибки поля type ошибкой разбора типа из файла.
func typeError(errs models.FieldErrors, err error) models.FieldErrors {
	out := slices.DeleteFunc(slices.Clone(errs), func(e models.FieldError) bool { return e.Name == "type" })
	return append(out, models.FieldError{Name: "type", Message: err.Error()})
}

// entityRefName — FK-таблица для дерева: у ссылки на черновик таблицы — его текущее имя (у безымянного — uuid, FAQ 15).
func (r *Repositories) entityRefName(value string) string {
	return refName(value, func(id uuid.UUID) (string, bool) {
		d := r.entityDrafts.find(id)
		return entityNameOf(d), d != nil
	})
}

// linkTableNames — таблицы новых связующих колонок для дерева.
func (r *Repositories) linkTableNames(v models.EntityValues) []string {
	out := make([]string, len(v.LinkTables))
	for i, target := range v.LinkTables {
		out[i] = r.entityRefName(target)
	}

	return out
}

func entityNameOf(d *Draft[models.EntityValues]) string {
	if d == nil {
		return ""
	}
	return d.Values.Name
}

func refName(value string, draft func(uuid.UUID) (string, bool)) string {
	id, err := uuid.Parse(value)
	if err != nil {
		return value
	}
	if name, ok := draft(id); ok && name != "" {
		return name
	}
	return value
}

// relationNodes — связи таблицы table из связей сервиса rels.
func relationNodes(s *models.Service, rels []models.Relation, table string) []*RelationNode {
	out := []*RelationNode{}
	for _, rel := range rels {
		if rel.Table != table {
			continue
		}
		n := &RelationNode{Id: s.RelationId(rel), Relation: rel, Errors: models.FieldErrors{}}
		if rel.Name == "" {
			n.Errors = models.FieldErrors{{Name: "name", Message: models.RequiredMessage}}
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

// sortedByName — копия items в порядке sortByName.
func sortedByName[T any](items []T, name func(T) string) []T {
	items = slices.Clone(items)
	sortByName(items, name)

	return items
}

func boolOrder(b bool) int {
	if b {
		return 1
	}
	return 0
}
