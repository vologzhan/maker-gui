package models

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// DraftValues — значения узла из запроса создания или изменения; Validate — все собственные ошибки полей.
type DraftValues interface {
	Validate() FieldErrors
}

// RequiredMessage — сообщение об обязательном поле, которое не заполнено.
const RequiredMessage = "required"

var (
	snakeName = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	kebabName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	// routePath — путь маршрута: пустой или из сегментов "/seg", "/:param".
	routePath = regexp.MustCompile(`^(/[A-Za-z0-9_.*:\-]*)*$`)
)

// HttpMethods — методы, которые можно выбрать для endpoint.
var HttpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

var fieldSources = []string{typeconv.SourcePath, typeconv.SourceQuery, typeconv.SourceBody}

// Missing — имена полей с ошибкой required; пусто — обязательные заполнены.
func Missing(errs FieldErrors) []string {
	out := []string{}
	for _, e := range errs {
		if e.Message == RequiredMessage {
			out = append(out, e.Name)
		}
	}
	return out
}

// Invalid — ошибки, кроме required (их решает черновик); nil, если таких нет.
func Invalid(errs FieldErrors) error {
	var out FieldErrors
	for _, e := range errs {
		if e.Message != RequiredMessage {
			out = append(out, e)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func required(name string) FieldErrors {
	return FieldErrors{{Name: name, Message: RequiredMessage}}
}

func bad(name, format string, args ...any) FieldErrors {
	return FieldErrors{{Name: name, Message: fmt.Sprintf(format, args...)}}
}

// snake — непустое значение в snake_case; пустое допустимо.
func snake(name, value string) FieldErrors {
	if value == "" || snakeName.MatchString(value) {
		return nil
	}
	return bad(name, "'%s' must be snake_case (a-z, 0-9, _), e.g. get_active", value)
}

// maxFileName — длина имени, которое становится именем файла или папки: предел файловой системы —
// 255 байт, остаток — на расширение и окончания из шаблона.
const maxFileName = 240

func fileName(name, value string) FieldErrors { return maxLength(name, value, maxFileName) }

// maxDbName — длина имени таблицы и колонки: длиннее Postgres молча обрезает.
const maxDbName = 63

func dbName(name, value string) FieldErrors { return maxLength(name, value, maxDbName) }

func maxLength(name, value string, limit int) FieldErrors {
	if len(value) <= limit {
		return nil
	}

	return bad(name, "name is too long: %d characters, at most %d allowed", len(value), limit)
}

// requiredSnake — обязательное имя в snake_case.
func requiredSnake(name, value string) FieldErrors {
	if value == "" {
		return required(name)
	}
	return snake(name, value)
}

func kebab(name, value string) FieldErrors {
	if kebabName.MatchString(value) {
		return nil
	}
	return bad(name, "'%s' must be kebab-case (a-z, 0-9, -), e.g. service-1", value)
}

func path(value string) FieldErrors {
	if routePath.MatchString(value) {
		return nil
	}
	return bad("path", "'%s' must be empty or like /items/:id", value)
}

func httpMethod(value string) FieldErrors {
	if value == "" || slices.Contains(HttpMethods, value) {
		return nil
	}
	return bad("method", "'%s' must be one of %v", value, HttpMethods)
}

// ServiceValues — значения сервиса; Template — набор шаблонов (у черновика сервиса родителя-узла нет).
type ServiceValues struct {
	Template string
	Name     string
}

func (v ServiceValues) Validate() FieldErrors {
	if v.Name == "" {
		return required("name")
	}
	return append(kebab("name", v.Name), fileName("name", v.Name)...)
}

// EntityValues — значения таблицы. Связующая пара связки m2m — LinkColumns (FK-колонки таблицы) и
// LinkTables (таблицы, на которые создаются новые FK-колонки: имя записанной таблицы или id
// черновика, FAQ 15), вместе две; обе пусты — пара не меняется.
type EntityValues struct {
	Name        string
	M2m         bool
	LinkColumns []uuid.UUID
	LinkTables  []string
}

func (v EntityValues) Validate() FieldErrors {
	return slices.Concat(requiredSnake("name", v.Name), dbName("name", v.Name), v.linkPairErrors())
}

// linkPairErrors — связующая пара (FAQ 11, 13, 18): без галочки m2m колонок нет, с ней — пусто или
// ровно две разные колонки или таблицы.
func (v EntityValues) linkPairErrors() FieldErrors {
	ids, count := v.LinkColumns, len(v.LinkColumns)+len(v.LinkTables)
	switch {
	case !v.M2m && len(ids) > 0:
		return bad("link_columns", "must be empty when m2m is false")
	case count != 0 && count != LinkSlots && len(ids) == 0:
		return bad("link_tables", "many-to-many table needs exactly %d tables", LinkSlots)
	case count != 0 && count != LinkSlots:
		return bad("link_columns", "must be empty or contain 2 columns")
	case len(ids) == 2 && ids[0] == ids[1]:
		return bad("link_columns", "columns must differ")
	}
	return nil
}

// ControllerValues — значения контроллера.
type ControllerValues struct {
	Name string
	Path string
}

func (v ControllerValues) Validate() FieldErrors {
	return slices.Concat(requiredSnake("name", v.Name), fileName("name", v.Name), path(v.Path))
}

// DtoValues — значения DTO-типа.
type DtoValues struct {
	Name string
}

func (v DtoValues) Validate() FieldErrors {
	return requiredSnake("name", v.Name)
}

// AttributeValues — значения колонки.
type AttributeValues struct {
	NameDb     string
	Type       typeconv.ColumnType
	Default    string
	FkTable    string
	FkColumn   string
	FkType     string
	Nullable   bool
	PrimaryKey bool
	Unique     bool
	// Link — связующая колонка связки m2m (входит в связующую пару, Attribute.Link); задаётся сервером, не запросом
	Link bool
	// PkRow — строка PK таблицы; задаётся сервером (FAQ 40)
	PkRow bool
}

// Validate — ошибки колонки: имя, тип, fk_table, связующая колонка и правила строки PK (FAQ 2, 8).
func (v AttributeValues) Validate() FieldErrors {
	errs := append(requiredSnake("name_db", v.NameDb), dbName("name_db", v.NameDb)...)
	if v.Type.Name == "" {
		errs = append(errs, required("type")...)
	}
	if v.Type.Name == typeconv.ColumnFk && v.FkTable == "" {
		errs = append(errs, required("fk_table")...)
	}
	if err := v.Type.CheckLength(); err != nil {
		errs = append(errs, FieldError{Name: "type", Message: err.Error()})
	}
	if v.FkTable != "" && v.Type.Name != typeconv.ColumnFk {
		errs = append(errs, bad("fk_table", "only for type fk")...)
	}
	if v.Link && v.Type.Name != typeconv.ColumnFk {
		errs = append(errs, bad("type", "link column of many-to-many table must be fk")...)
	}
	if v.PkRow {
		errs = append(errs, v.primaryKeyErrors()...)
	}

	return errs
}

// primaryKeyErrors — у строки PK тип int или uuid, без NULL; Default только автоматический у uuid (FAQ 2, 8).
func (v AttributeValues) primaryKeyErrors() FieldErrors {
	var errs FieldErrors
	if v.Type.Name != "int" && v.Type.Name != "uuid" {
		errs = append(errs, bad("primary_key", "type must be int or uuid")...)
	}
	if v.Nullable {
		errs = append(errs, bad("primary_key", "nullable is not allowed")...)
	}
	if v.Default != "" && !(v.Type.Name == "uuid" && v.Default == genRandomUuid) {
		errs = append(errs, bad("primary_key", "default is not allowed")...)
	}

	return errs
}

// EndpointValues — значения endpoint: имя в snake_case, метод в верхнем регистре.
type EndpointValues struct {
	Name   string
	Method string
	Path   string
}

func (v EndpointValues) Validate() FieldErrors {
	errs := append(requiredSnake("name", v.Name), fileName("name", v.Name)...)
	if v.Method == "" {
		errs = append(errs, required("method")...)
	} else {
		errs = append(errs, httpMethod(v.Method)...)
	}
	return append(errs, path(v.Path)...)
}

// FieldValues — значения поля DTO; Source — только у полей request.
type FieldValues struct {
	Part   Part
	Name   string
	Type   typeconv.FieldType
	Source string
}

// Validate — ошибки поля: имя и тип в snake_case (тип — ещё и id черновика DTO, FAQ 15), тип и источник обязательны (источник — у полей request).
func (v FieldValues) Validate() FieldErrors {
	errs := requiredSnake("name", v.Name)
	if v.Type.Name == "" {
		errs = append(errs, required("type")...)
	}
	if !IsDraftRef(v.Type.Name) {
		errs = append(errs, snake("type", v.Type.Name)...)
	}
	switch {
	case v.Source == "" && v.Part == PartRequest:
		errs = append(errs, required("source")...)
	case v.Source != "" && !slices.Contains(fieldSources, v.Source):
		errs = append(errs, bad("source", "'%s' must be one of %v", v.Source, fieldSources)...)
	}
	return errs
}

// Values — значения колонки; тип из файла, который не разобран, пуст (ошибка — Column).
func (a *Attribute) Values() AttributeValues {
	ct, _ := a.Column()
	return AttributeValues{
		NameDb:     a.NameDb(),
		Type:       ct,
		Default:    a.Default(),
		FkTable:    a.FkTable(),
		FkColumn:   a.FkColumn(),
		FkType:     a.fkType(),
		Nullable:   a.Nullable(),
		PrimaryKey: a.PrimaryKey(),
		Unique:     a.Unique(),
		Link:       a.Link(),
		PkRow:      a.pkRow(),
	}
}

func (e *Endpoint) Values() EndpointValues {
	return EndpointValues{strcase.ToSnake(e.Name()), e.Method(), e.Path()}
}

// Values — значения поля; ошибка — неизвестный тип (значения без типа всё равно возвращаются).
func (f *Field) Values() (FieldValues, error) {
	t, err := f.Type()
	return FieldValues{f.part, f.Name(), t, f.Source()}, err
}
