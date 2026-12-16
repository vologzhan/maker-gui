package models

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"path/filepath"
	stdslices "slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

const (
	dtoName          = "name"
	dtoFactoryParams = "factory_params"
	dtoFactoryBody   = "factory_body"
	// dtoSource — имя Dto в источнике клиента
	dtoSource = "source"
)

const (
	// factoryPrefix — имя фабрики New<Имя> в snake_case
	factoryPrefix = "new_"
	// tsSourcesType — тип Sources, который TS-файл раздела Request импортирует из http.ts
	tsSourcesType = "sources"
)

// Dto — именованный тип раздела Request или Response с фабрикой New<Имя>().
type Dto struct {
	node   *maker.Node
	file   *DtoFile
	fields []*Field
}

func (d *Dto) Id() uuid.UUID    { return d.node.Id() }
func (d *Dto) Name() string     { return SnakeName(d.node.ValueString(dtoName)) }
func (d *Dto) File() *DtoFile   { return d.file }
func (d *Dto) Section() Section { return d.file.section }

// goName — имя Go-типа. Прочитанное с диска берётся как есть: UserDTO — не UserDto.
// У клиента Request и Response лежат в одном пакете: раздел — окончание типа.
func (d *Dto) goName() string {
	name := pascalName(d.node.ValueString(dtoName))
	if d.file.client != nil {
		name += strcase.ToPascal(string(d.Section()))
	}

	return name
}

func pascalName(name string) string {
	if first, _ := utf8.DecodeRuneInString(name); unicode.IsUpper(first) {
		return name
	}

	return strcase.ToPascal(name)
}

// Source — имя Dto в источнике клиента; пусто — ссылки нет.
func (d *Dto) Source() string { return SnakeName(d.node.ValueString(dtoSource)) }

// SetSource задаёт ссылку Dto клиента на Dto источника name; пусто — убирает её.
func (d *Dto) SetSource(name string) error {
	return d.node.SetValues(map[string]string{dtoSource: pascalName(name)})
}

// typeName — тип с пакетом раздела: так он записан у endpoint и в TS. Dto клиента — в пакете методов.
func (d *Dto) typeName() string {
	if d.file.client != nil {
		return d.goName()
	}

	return string(d.Section()) + "." + d.goName()
}

// Fields — поля Dto в порядке кода.
func (d *Dto) Fields() ([]*Field, error) {
	if d.fields == nil {
		nodes, err := d.node.Children("field")
		if err != nil {
			return nil, err
		}

		d.fields = make([]*Field, 0, len(nodes))
		for _, node := range nodes {
			d.fields = append(d.fields, &Field{node, d})
		}
	}

	return d.fields, nil
}

// Dtos — все Dto раздела: по файлам, внутри файла — в порядке кода.
func (s *dtoSpace) Dtos(section Section) ([]*Dto, error) {
	files, err := s.listFiles(section)
	if err != nil {
		return nil, err
	}

	out := []*Dto{}
	for _, f := range files {
		dtos, err := f.Dtos()
		if err != nil {
			return nil, err
		}
		out = append(out, dtos...)
	}

	return out, nil
}

// FindDto — Dto раздела по id; nil — такого нет.
func (s *dtoSpace) FindDto(section Section, id uuid.UUID) (*Dto, error) {
	return s.findDto(section, func(d *Dto) bool { return d.Id() == id })
}

func (s *dtoSpace) findDto(section Section, match func(*Dto) bool) (*Dto, error) {
	dtos, err := s.Dtos(section)
	if err != nil {
		return nil, err
	}
	for _, d := range dtos {
		if match(d) {
			return d, nil
		}
	}

	return nil, nil
}

// Rename переименовывает Dto вместе с фабрикой, полями раздела и endpoint, которые на него
// ссылаются.
func (d *Dto) Rename(name string) error {
	name = SnakeName(name)
	space, section := d.file.space, d.Section()
	if err := space.checkDtoName(section, name, d); err != nil {
		return err
	}

	// в коде ссылка — имя типа: поля и endpoint собираются, пока оно прежнее
	refs, err := space.DtoRefs(section)
	if err != nil {
		return err
	}
	endpoints, err := space.DtoEndpoints(d)
	if err != nil {
		return err
	}

	values := map[string]string{dtoName: name}
	if !d.FactoryChanged() {
		values[dtoFactoryBody] = factoryBody(strcase.ToPascal(name))
	}
	if err := d.node.SetValues(values); err != nil {
		return err
	}

	for _, r := range refs {
		if r.To != d.Id() {
			continue
		}
		if err := r.field.node.SetValues(dtoTypeValues(d)); err != nil {
			return err
		}
	}
	for _, e := range endpoints {
		if err := e.node.SetValues(endpointDtoValues(section, d)); err != nil {
			return err
		}
	}

	return nil
}

// Move переносит Dto в другой файл раздела вместе с фабрикой (№30). Ссылки на него не меняются.
func (d *Dto) Move(file *DtoFile) error {
	if file == d.file {
		return nil
	}
	if file.space != d.file.space || file.section != d.Section() {
		return FieldErr("file_id", "file '%s' is not in %s of service '%s'", file.Name(), d.Section(), d.file.service.Name())
	}
	if _, err := file.Dtos(); err != nil {
		return err
	}
	if err := d.node.Move(file.node); err != nil {
		return FieldErr("file_id", "%s", err)
	}

	d.file.dtos = slices.Delete(d.file.dtos, d)
	file.dtos = append(file.dtos, d)
	d.file = file

	return nil
}

// Delete удаляет Dto вместе с полями и фабрикой. Поля, которые на него ссылаются, выбирает
// список удаления, здесь их не трогаем.
func (d *Dto) Delete() error {
	if err := d.node.Delete(); err != nil {
		return err
	}

	d.file.dtos = slices.Delete(d.file.dtos, d)

	return nil
}

// FactoryChanged — фабрику написал человек: параметры или тело не равны заготовке maker (Р8).
// Фабрики, удалённой из файла, править не нужно, у Dto клиента её нет.
func (d *Dto) FactoryChanged() bool {
	if d.file.client != nil {
		return false
	}
	params, body := d.node.ValueString(dtoFactoryParams), d.node.ValueString(dtoFactoryBody)

	return params != "" || body != "" && body != factoryBody(d.goName())
}

// factoryBody — заготовка тела New<goName>().
func factoryBody(goName string) string { return "\treturn &" + goName + "{}" }

// NewDto создаёт Dto в файле вместе с заготовкой фабрики.
func NewDto(file *DtoFile, id uuid.UUID, name string) (*Dto, error) {
	return newDtoAt(file, id, name, math.MaxInt)
}

// newDtoAt — NewDto на месте index среди Dto файла; больше их числа — в конец.
func newDtoAt(file *DtoFile, id uuid.UUID, name string, index int) (*Dto, error) {
	name = SnakeName(name)
	if err := file.space.checkDtoName(file.section, name, nil); err != nil {
		return nil, err
	}

	node, err := file.node.CreateChildAt(file.dtoNamespace(), id, map[string]string{
		dtoName:        name,
		dtoFactoryBody: factoryBody(strcase.ToPascal(name)),
	}, index)
	if err != nil {
		return nil, err
	}

	dto := &Dto{node, file, []*Field{}}
	file.dtos = insertAt(file.dtos, dto, index)

	return dto, nil
}

func insertAt[T any](items []T, item T, index int) []T {
	return stdslices.Insert(items, min(index, len(items)), item)
}

func (s *dtoSpace) checkDtoName(section Section, name string, self *Dto) error {
	if errs := (DtoValues{Name: name}).Validate(); len(errs) > 0 {
		return errs
	}

	dtos, err := s.Dtos(section)
	if err != nil {
		return err
	}
	var others []string
	for _, d := range dtos {
		if d != self {
			others = append(others, d.Name())
		}
	}

	return s.nameFree(section, name, others)
}

// CheckDtoNameFree — имя Dto не занято в разделе (№37) и не сталкивается с фабрикой: type NewUser
// и func NewUser — одно имя Go (Р7). sources в Request — имя импорта TS (№50). Имена — в записи
// SnakeName.
func CheckDtoNameFree(section Section, name string, others []string) error {
	if section == SectionRequest && name == tsSourcesType {
		return FieldErr("name", "'%s' is reserved", name)
	}
	for _, other := range others {
		switch {
		case other == name:
			return NameTaken("name", "Dto '%s' already exists in %s", name, section)
		case name == factoryPrefix+other, other == factoryPrefix+name:
			return NameTaken("name", "name '%s' conflicts with the factory of Dto '%s'", name, other)
		}
	}

	return nil
}

// CheckClientDtoNameFree — имя Dto не занято в разделе клиента: фабрик и файлов TS у него нет.
func CheckClientDtoNameFree(section Section, name string, others []string) error {
	if stdslices.Contains(others, name) {
		return NameTaken("name", "Dto '%s' already exists in %s", name, section)
	}

	return nil
}

// DtoRef — поле object: Dto From содержит Dto To. Indirect — через array или optional.
type DtoRef struct {
	Field, From, To uuid.UUID
	Indirect        bool

	field *Field
}

// DtoRefs — записанные поля object раздела. Поля с неизвестным типом пропускаются: это не ссылки.
func (s *dtoSpace) DtoRefs(section Section) ([]DtoRef, error) {
	dtos, err := s.Dtos(section)
	if err != nil {
		return nil, err
	}

	var out []DtoRef
	for _, d := range dtos {
		fields, err := d.Fields()
		if err != nil {
			return nil, err
		}
		for _, f := range fields {
			if t, err := f.Type(); err == nil && t.Name == typeconv.Object {
				out = append(out, newDtoRef(f.Id(), d.Id(), t, f))
			}
		}
	}

	return out, nil
}

func newDtoRef(field, from uuid.UUID, t typeconv.FieldType, f *Field) DtoRef {
	return DtoRef{Field: field, From: from, To: t.Dto, Indirect: t.Array || t.Optional, field: f}
}

// RecursiveFields — поля, из-за которых Dto содержит сам себя: круг, где ни одно поле не array и
// не optional (№31). Такой Go-тип не компилируется.
func RecursiveFields(refs []DtoRef) map[uuid.UUID]bool {
	next := map[uuid.UUID][]uuid.UUID{}
	for _, r := range refs {
		if !r.Indirect {
			next[r.From] = append(next[r.From], r.To)
		}
	}

	out := map[uuid.UUID]bool{}
	for _, r := range refs {
		if !r.Indirect && reaches(next, r.To, r.From, map[uuid.UUID]bool{}) {
			out[r.Field] = true
		}
	}

	return out
}

// reaches — из from по рёбрам next можно прийти в to.
func reaches(next map[uuid.UUID][]uuid.UUID, from, to uuid.UUID, seen map[uuid.UUID]bool) bool {
	if from == to {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	for _, id := range next[from] {
		if reaches(next, id, to, seen) {
			return true
		}
	}

	return false
}

// FactoryMethods — Dto раздела, у которых в файлах фабрик есть методы: maker их не пишет и не правит
// (№51). Значения — имена файлов Dto, рядом с которыми лежат фабрики: после переноса Dto его методы
// остаются в прежнем файле.
func (s *Service) FactoryMethods(section Section) (map[uuid.UUID][]string, error) {
	dtos, err := s.Dtos(section)
	if err != nil {
		return nil, err
	}

	const suffix = "_factory.go"
	dir := filepath.Join(s.Dir(), filepath.Dir(filepath.Dir(s.root.apiFile())), string(section))
	paths, err := filepath.Glob(filepath.Join(dir, "*"+suffix))
	if err != nil {
		return nil, err
	}

	out := map[uuid.UUID][]string{}
	for _, path := range paths {
		// файл с ошибкой синтаксиса разбирается до неё: предупреждение не должно мешать правке
		file, _ := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		types := receivers(file)
		for _, d := range dtos {
			if types[d.goName()] {
				out[d.Id()] = append(out[d.Id()], SnakeName(strings.TrimSuffix(filepath.Base(path), suffix)))
			}
		}
	}

	return out, nil
}

// receivers — имена типов, у которых в файле есть методы.
func receivers(file *ast.File) map[string]bool {
	out := map[string]bool{}
	if file == nil {
		return out
	}
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok || f.Recv == nil || len(f.Recv.List) == 0 {
			continue
		}
		typ := f.Recv.List[0].Type
		if star, ok := typ.(*ast.StarExpr); ok {
			typ = star.X
		}
		if name, ok := typ.(*ast.Ident); ok {
			out[name.Name] = true
		}
	}

	return out
}
