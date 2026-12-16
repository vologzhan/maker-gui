package models

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/util/typeconv"
	"github.com/vologzhan/maker/source"
	"github.com/vologzhan/maker/template"
)

const (
	serviceName   = "name"
	serviceModule = "module"
	// serviceHasClients — контроллеры сервиса принимают клиентов (№22); у прежних сервисов пусто
	serviceHasClients = "has_clients"
	// moduleOwner — начало Go-модуля нового сервиса (№9)
	moduleOwner = "github.com/vologzhan/"
)

type Service struct {
	dtoSpace
	node        *maker.Node
	root        *Root
	entities    []*Entity
	controllers []*Controller
	files       map[Section][]*DtoFile
	hasApi      bool
	clients     []*Client
	hasClients  bool
}

func (s *Service) Id() uuid.UUID { return s.node.Id() }
func (s *Service) Name() string  { return s.node.ValueString(serviceName) }

// Flush записывает изменения. Если файл изменился вне maker-gui, ничего не
// записывается, а исходники набора перечитываются.
func (s *Service) Flush() error { return s.reloadChanged(s.node.Flush()) }

// CheckUnchanged — файлы, которые запишет Flush, не менялись на диске; иначе — то же, что у Flush. Так
// проверяются все сервисы правки до записи первого (№36).
func (s *Service) CheckUnchanged() error { return s.reloadChanged(s.node.CheckUnchanged()) }

// reloadChanged перечитывает исходники набора, если ошибка записи err — файл изменился на диске.
func (s *Service) reloadChanged(err error) error {
	var changed *source.ErrChangedOnDisk
	if errors.As(err, &changed) {
		if reloadErr := s.root.Reload(); reloadErr != nil {
			return errors.Join(err, reloadErr)
		}
		return &ChangedOnDiskError{err}
	}

	return err
}

func (s *Service) Root() *Root { return s.root }

// HasEntities — в шаблоне сервиса есть модели БД.
func (s *Service) HasEntities() bool { return s.node.HasNamespace("entity") }

// HasApi — у сервиса есть раздел API: папка api нынешнего формата, а не только место в шаблоне (№47).
func (s *Service) HasApi() bool { return s.hasApi }

// CheckApi — в сервисе можно создать контроллер или файл Dto.
func (s *Service) CheckApi() error {
	if s.hasApi {
		return nil
	}

	return badRequest("service '%s' has no API section: file '%s' is missing", s.Name(), s.root.apiFile())
}

// ServiceCaps — что есть в шаблоне сервисов набора; у черновика сервиса узла нет, поэтому — по набору.
type ServiceCaps struct {
	Entities   bool
	Api        bool
	Migrations bool
	Clients    bool
}

// ServiceCaps — возможности сервисов набора по его шаблону.
func (r *Root) ServiceCaps() ServiceCaps {
	return ServiceCaps{
		Entities:   r.templateHas("service", "entity"),
		Api:        r.apiFile() != "",
		Migrations: r.templateHas("service", migrationNamespace),
		Clients:    r.namespaceFile(clientNamespace) != "",
	}
}

// apiFile — путь от папки сервиса к Go-файлу, который подключает контроллеры (api/controller/di.go);
// пусто — в шаблоне набора нет API.
func (r *Root) apiFile() string { return r.namespaceFile("controller") }

// namespaceFile — путь от папки сервиса к первому файлу, в котором лежат записи узлов nspace сервиса;
// пусто — в шаблоне набора таких узлов нет.
func (r *Root) namespaceFile(nspace string) string {
	if !r.templateHas("service", nspace) {
		return ""
	}
	for _, entry := range r.set.Template.Children["service"].Children[nspace].Entrypoints {
		src, err := template.UpToFsNode(entry.Parent())
		if err != nil {
			continue
		}
		if _, ok := src.(*template.File); ok {
			return pathInService(src)
		}
	}

	return ""
}

// pathInService — путь файла шаблона от папки сервиса; имена на этом пути — без вставок.
func pathInService(src template.Fs) string {
	path := ""
	for ; src != nil && !template.IsEntry(src); src = src.ParentFs() {
		name := ""
		for _, n := range src.NameNodes() {
			switch n := n.(type) {
			case *template.Word:
				name += n.Value
			case *template.Separator:
				name += n.Value
			}
		}
		path = filepath.Join(name, path)
	}

	return path
}

// onDisk — в папке сервиса dir есть файл namespaceFile.
func (r *Root) onDisk(dir, nspace string) bool {
	file := r.namespaceFile(nspace)
	if file == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(r.set.SrcDir, dir, file))

	return err == nil
}

// templateHas — в шаблоне набора есть цепочка пространств имён path от корня.
func (r *Root) templateHas(path ...string) bool {
	ns := r.set.Template
	for _, name := range path {
		if ns = ns.Children[name]; ns == nil {
			return false
		}
	}
	return true
}

func (s *Service) Entities() ([]*Entity, error) {
	if !s.HasEntities() {
		return []*Entity{}, nil
	}

	if s.entities == nil {
		nodes, err := s.node.Children("entity")
		if err != nil {
			return nil, err
		}

		s.entities = make([]*Entity, 0, len(nodes))

		for _, node := range nodes {
			_ = newEntity(node, s, nil)
		}
		// s.entities уже заданы: чтение связей (fileRelations) снова зовёт Entities
		if err := s.readLinkPairs(); err != nil {
			s.entities = nil
			return nil, err
		}
	}

	return s.entities, nil
}

// readLinkPairs — связующие пары связок из файлов до любой правки (FAQ 7): переименование связки
// до SyncRelations пару не теряет.
func (s *Service) readLinkPairs() error {
	files, err := s.fileRelations()
	if err != nil {
		return err
	}
	for _, e := range s.entities {
		if err := e.readLinkPair(files); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) Controllers() ([]*Controller, error) {
	if !s.hasApi {
		return []*Controller{}, nil
	}

	if s.controllers == nil {
		nodes, err := s.node.Children("controller")
		if err != nil {
			return nil, err
		}

		s.controllers = make([]*Controller, 0, len(nodes))

		for _, node := range nodes {
			_ = newController(node, s, nil)
		}
	}

	return s.controllers, nil
}

func NewService(root *Root, id uuid.UUID, name string) (*Service, error) {
	if err := root.CheckNotFixed(); err != nil {
		return nil, err
	}
	if err := root.checkServiceNameFree(name, nil); err != nil {
		return nil, err
	}

	values, err := servicePortValues(root)
	if err != nil {
		return nil, err
	}
	values[serviceName] = name
	values[serviceModule] = moduleOwner + name
	caps := root.ServiceCaps()
	values[serviceHasClients] = typeconv.BoolToString(caps.Clients)

	node, err := root.set.Node.CreateChild("service", id, values)
	if err != nil {
		return nil, err
	}

	service := newService(node, root, caps.Api, caps.Clients)
	service.entities = []*Entity{}
	service.controllers = []*Controller{}
	service.clients = []*Client{}

	return service, nil
}

// Rename переименовывает сервис. Папка и вставки имени меняются при Flush.
func (s *Service) Rename(name string) error {
	if s.root.Fixed() {
		return forbidden("service '%s' is fixed in template set '%s'", s.Name(), s.root.Name())
	}
	if err := s.root.checkServiceNameFree(name, s); err != nil {
		return err
	}

	return s.node.SetValues(map[string]string{
		serviceName:   name,
		serviceModule: renamedModule(s.node.ValueString(serviceModule), s.Name(), name),
	})
}

// renamedModule — путь Go-модуля после переименования сервиса: меняется, только если последний
// сегмент — прежнее имя сервиса (Р3).
func renamedModule(module, from, to string) string {
	owner, ok := strings.CutSuffix(module, from)
	if !ok || owner != "" && !strings.HasSuffix(owner, "/") {
		return module
	}

	return owner + to
}

// Delete удаляет сервис: папка удаляется при Flush.
func (s *Service) Delete() error {
	if s.root.Fixed() {
		return forbidden("service '%s' is fixed in template set '%s'", s.Name(), s.root.Name())
	}
	if err := s.node.Delete(); err != nil {
		return err
	}

	s.root.forgetService(s)

	return nil
}

func newService(node *maker.Node, root *Root, hasApi, hasClients bool) *Service {
	service := &Service{node: node, root: root, files: map[Section][]*DtoFile{}, hasApi: hasApi, hasClients: hasClients}
	service.dtoSpace = dtoSpace{service.DtoFiles, service.endpoints, CheckDtoNameFree}
	root.services = append(root.services, service)

	return service
}

// FindController ищет контроллер по имени без учёта регистра записи (snake/kebab).
func (s *Service) FindController(name string) (*Controller, error) {
	controllers, err := s.Controllers()
	if err != nil {
		return nil, err
	}

	for _, c := range controllers {
		if strcase.ToSnake(c.Name()) == strcase.ToSnake(name) {
			return c, nil
		}
	}

	return nil, nil
}

// FkTargets — цели FK-колонок сервиса до правки таблиц: id колонки → цель (FAQ 6).
type FkTargets map[uuid.UUID]fkTarget

type fkTarget struct {
	table  string  // fk_table из файла
	entity *Entity // таблица-цель; nil — таблицы с таким именем нет
}

// FkTargets — снимок целей FK-колонок по именам из файлов: после правки цель
// опознаётся по таблице, а не по имени (переименование цели не рвёт ссылку).
func (s *Service) FkTargets() (FkTargets, error) {
	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}
	out := FkTargets{}
	err = eachRef(entities, (*Attribute).FkTable, func(a *Attribute) error {
		out[a.Id()] = fkTarget{a.FkTable(), entityByName(entities, a.FkTable())}
		return nil
	})

	return out, err
}

// SyncFks переписывает fk_table, fk_column и тип FK-колонок по текущему PK цели (FAQ 6).
// Цель — из before, если fk_table колонки в этой правке не менялся, иначе по имени.
// Цели нет или её PK не int/uuid — колонка остаётся как есть.
func (s *Service) SyncFks(before FkTargets) error {
	entities, err := s.Entities()
	if err != nil {
		return err
	}

	return eachRef(entities, (*Attribute).FkTable, func(a *Attribute) error {
		target := entityByName(entities, a.FkTable())
		if t, ok := before[a.Id()]; ok && t.table == a.FkTable() {
			target = t.entity
		}
		if target == nil {
			return nil
		}
		return a.followTarget(target)
	})
}

// EkTargets — таблицы сервиса до правки: за целью следуют только EK, чья цель изменилась («Устройство» п. 3).
type EkTargets map[*Entity]ekTarget

// ekTarget — то, от чего зависит колонка EK: имя таблицы, имя и тип её PK.
type ekTarget struct{ table, pk, typ string }

// EkTargets — снимок таблиц сервиса как целей EK.
func (s *Service) EkTargets() (EkTargets, error) {
	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}
	out := EkTargets{}
	for _, e := range entities {
		if out[e], err = e.ekTarget(); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (e *Entity) ekTarget() (ekTarget, error) {
	attrs, err := e.Attributes()
	if err != nil {
		return ekTarget{}, err
	}
	out := ekTarget{table: e.NameDb()}
	for _, a := range attrs {
		if a.pkRow() {
			out.pk, out.typ = a.NameDb(), a.dbType()
		}
	}

	return out, nil
}

// FollowEks переписывает ссылку и тип колонок EK сервиса s на таблицы сервиса target, которые изменились
// после снимка before. Прежнее расхождение остальных остаётся.
func (s *Service) FollowEks(target *Service, before EkTargets) error {
	after, err := target.EkTargets()
	if err != nil {
		return err
	}
	changed := map[string]*Entity{}
	for e, now := range after {
		if was, ok := before[e]; ok && was != now {
			changed[was.table] = e
		}
	}
	entities, err := s.Entities()
	if err != nil {
		return err
	}

	return eachRef(entities, (*Attribute).EkTable, func(a *Attribute) error {
		table, ok := changed[a.EkTable()]
		if !ok || a.ek().Service != target.Name() {
			return nil
		}
		return a.followTarget(table)
	})
}

// eachRef вызывает fn для каждой записанной колонки таблиц, у которой есть ссылка ref (FkTable или EkTable).
func eachRef(entities []*Entity, ref func(*Attribute) string, fn func(a *Attribute) error) error {
	for _, e := range entities {
		attrs, err := e.Attributes()
		if err != nil {
			return err
		}
		for _, a := range attrs {
			if ref(a) == "" {
				continue
			}
			if err := fn(a); err != nil {
				return err
			}
		}
	}

	return nil
}

func entityByName(entities []*Entity, nameDb string) *Entity {
	for _, e := range entities {
		if e.NameDb() == nameDb {
			return e
		}
	}

	return nil
}
