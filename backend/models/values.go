package models

import (
	"errors"
	"fmt"
	"go/token"
	"regexp"
	"slices"
	"strconv"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/util/typeconv"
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

// headerToken — имя HTTP-заголовка без кавычек и обратных кавычек: оно попадает в теги Go и строку TS.
var headerToken = regexp.MustCompile(`^[A-Za-z0-9!#$%&*+.^_|~-]+$`)

// SnakeName — имя файла или Dto в snake_case, как оно прочитается с диска (№43): UserProfile →
// user_profile, user_create_2 → user_create2. Узлы создаются и сравниваются в этой записи.
func SnakeName(name string) string {
	return strcase.ToSnake(strcase.ToPascal(strcase.ToSnake(name)))
}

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
	return slices.Concat(requiredSnake("name", v.Name), fileName("name", v.Name), notReserved(v.Name, controllerReserved), path(v.Path))
}

// controllerReserved — имена, которые контроллеру не подходят: файлов Dto с именем index не бывает,
// остальные в TS-файле контроллера заняты импортами (№52).
var controllerReserved = []string{tsIndexFile, string(SectionRequest), string(SectionResponse), "call"}

func notReserved(name string, reserved []string) FieldErrors {
	if !slices.Contains(reserved, name) {
		return nil
	}
	return bad("name", "'%s' is reserved", name)
}

// tsIndexFile — имя, занятое файлом index.ts, который собирает файлы раздела (Р5).
const tsIndexFile = "index"

// DtoFileValues — значения файла Dto. Owner — черновик контроллера, который создаст файл: имя файла
// (Name пуст) следует за именем контроллера; у записанного файла владельца нет.
type DtoFileValues struct {
	Section Section
	Name    string
	Owner   uuid.UUID
}

func (v DtoFileValues) Validate() FieldErrors {
	name := SnakeName(v.Name)
	return slices.Concat(requiredSnake("name", name), fileName("name", name), notReserved(name, []string{tsIndexFile}))
}

// DtoValues — значения Dto.
type DtoValues struct {
	Name string
}

func (v DtoValues) Validate() FieldErrors {
	return requiredSnake("name", SnakeName(v.Name))
}

// EkRef — ссылка EK (FAQ 4): сервис и таблица заданы запросом, колонка и тип выводятся из PK цели.
type EkRef struct {
	Service string
	Table   string
	Column  string
	Type    string
}

// AttributeValues — значения колонки.
type AttributeValues struct {
	NameDb     string
	Type       typeconv.ColumnType
	Default    string
	FkTable    string
	FkColumn   string
	FkType     string
	Ek         EkRef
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
	errs = append(errs, v.fkErrors()...)
	if err := v.Type.CheckLength(); err != nil {
		errs = append(errs, FieldError{Name: "type", Message: err.Error()})
	}
	errs = append(errs, v.ekErrors()...)
	if v.Link && v.Type.Name != typeconv.ColumnFk {
		errs = append(errs, bad("type", "link column of many-to-many table must be fk")...)
	}
	if v.PkRow {
		errs = append(errs, v.primaryKeyErrors()...)
	}

	return errs
}

// fkErrors — таблица цели есть у типа fk и только у него.
func (v AttributeValues) fkErrors() FieldErrors {
	switch isFk := v.Type.Name == typeconv.ColumnFk; {
	case isFk && v.FkTable == "":
		return required("fk_table")
	case !isFk && v.FkTable != "":
		return bad("fk_table", "only for type fk")
	}

	return nil
}

// ekErrors — у типа ek сервис и таблица цели обязательны (остальное проверяет запись), у других их нет.
func (v AttributeValues) ekErrors() FieldErrors {
	var errs FieldErrors
	if v.Type.Name != typeconv.ColumnEk {
		if v.Ek.Service != "" || v.Ek.Table != "" {
			errs = bad("ek_table", "only for type ek")
		}
		return errs
	}
	if v.Ek.Service == "" {
		errs = append(errs, required("ek_service")...)
	}
	if v.Ek.Table == "" {
		errs = append(errs, required("ek_table")...)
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

// EndpointValues — значения endpoint: имя в snake_case, метод в верхнем регистре, id выбранных Dto
// (uuid.Nil — http.Empty). TimeoutMs и Retries — только у методов клиента; nil — как у клиента.
type EndpointValues struct {
	Name     string
	Method   string
	Path     string
	Request  uuid.UUID
	Response uuid.UUID

	TimeoutMs *int
	Retries   *int
}

// dto — id Dto, выбранного в разделе.
func (v *EndpointValues) dto(section Section) *uuid.UUID {
	if section == SectionRequest {
		return &v.Request
	}
	return &v.Response
}

func (v EndpointValues) Validate() FieldErrors {
	errs := append(requiredSnake("name", v.Name), fileName("name", v.Name)...)
	if v.Method == "" {
		errs = append(errs, required("method")...)
	} else {
		errs = append(errs, httpMethod(v.Method)...)
	}
	return slices.Concat(errs, path(v.Path), callErrors(v.TimeoutMs, v.Retries))
}

// CallErrors — ошибки таймаута и повторов метода клиента.
func (v EndpointValues) CallErrors() FieldErrors { return callErrors(v.TimeoutMs, v.Retries) }

// callErrors — ошибки таймаута и числа повторов; nil — не заданы.
func callErrors(timeoutMs, retries *int) FieldErrors {
	var errs FieldErrors
	if timeoutMs != nil && *timeoutMs < 1 {
		errs = append(errs, bad("timeout_ms", "'%d' must be greater than 0", *timeoutMs)...)
	}
	if retries != nil && *retries < 0 {
		errs = append(errs, bad("retries", "'%d' must not be negative", *retries)...)
	}

	return errs
}

// DefaultTimeoutMs — таймаут нового клиента; повторов у него нет (№40).
const DefaultTimeoutMs = 10000

// ClientValues — значения клиента: имя в kebab-case; Source — имя сервиса-источника, пусто — ручной.
type ClientValues struct {
	Name   string
	Source string
	ClientSettings
}

// ClientSettings — настройки клиента. EnvKey — начало ключа .env без _URL.
type ClientSettings struct {
	EnvKey    string
	Url       string
	TimeoutMs int
	Retries   int
}

var (
	clientUrl = regexp.MustCompile(`^https?://[^\s/]+\S*$`)
	envKey    = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
)

// clientReserved — имена, с которыми импорт в client/di.go не соберётся.
var clientReserved = []string{"c", "string", "init", "main", "vendor"}

func (v ClientValues) Validate() FieldErrors {
	if errs := CheckClientName(v.Name); len(errs) > 0 {
		return errs
	}

	return v.validate(true)
}

// CheckClientName — ошибки имени клиента: из него получаются папка и пакет Go.
func CheckClientName(name string) FieldErrors {
	if name == "" {
		return required("name")
	}
	errs := slices.Concat(kebab("name", name), fileName("name", name), notReserved(name, clientReserved))
	if token.IsKeyword(name) {
		errs = append(errs, bad("name", "'%s' is reserved", name)...)
	}

	return errs
}

// validate — ошибки настроек; адрес проверяется, только если он новый: вписанный руками остаётся.
func (s ClientSettings) validate(newUrl bool) FieldErrors {
	errs := callErrors(&s.TimeoutMs, &s.Retries)
	if !envKey.MatchString(s.EnvKey) {
		errs = append(errs, bad("env_key", "'%s' must be like USER_SERVICE", s.EnvKey)...)
	}
	switch {
	case !newUrl:
	case s.Url == "":
		errs = append(errs, required("url")...)
	case !clientUrl.MatchString(s.Url):
		errs = append(errs, bad("url", "'%s' must be like http://localhost:8080", s.Url)...)
	}

	return errs
}

func (s ClientSettings) nodeValues() map[string]string {
	return map[string]string{
		clientEnv:       s.EnvKey,
		clientTimeoutMs: strconv.Itoa(s.TimeoutMs),
		clientRetries:   strconv.Itoa(s.Retries),
	}
}

// FieldValues — значения поля Dto. Sources и Header — только у полей Request; пустой Header при
// источнике header — имя из имени поля (№39).
type FieldValues struct {
	Section Section
	Name    string
	Type    typeconv.FieldType
	Sources []string
	Header  string
}

// Validate — ошибки поля: имя, тип (у object — и выбранный Dto), источники. Набор источников
// любой, в том числе пустой (№32).
func (v FieldValues) Validate() FieldErrors {
	return slices.Concat(requiredSnake("name", v.Name), fieldType(v.Type), v.sourceErrors())
}

func fieldType(t typeconv.FieldType) FieldErrors {
	switch {
	case t.Name == "":
		return required("type")
	case t.Name == typeconv.Object && t.Dto == uuid.Nil:
		return required("dto_id")
	case t.Name != typeconv.Object && !typeconv.IsScalar(t.Name):
		return bad("type", "'%s' must be one of %v", t.Name, append(slices.Clone(typeconv.Scalars), typeconv.Object))
	}
	return nil
}

func (v FieldValues) sourceErrors() FieldErrors {
	if v.Section != SectionRequest && len(v.Sources) > 0 {
		return bad("sources", "only for fields of request")
	}
	for _, source := range v.Sources {
		if !slices.Contains(typeconv.SourcePriority, source) {
			return bad("sources", "'%s' must be one of %v", source, typeconv.SourcePriority)
		}
	}
	if slices.Contains(v.Sources, typeconv.SourceHeader) && v.Header != "" && !headerToken.MatchString(v.Header) {
		return bad("header", "'%s' must be a header name, e.g. User-Id", v.Header)
	}
	return nil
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
		Ek:         a.ek(),
		Nullable:   a.Nullable(),
		PrimaryKey: a.PrimaryKey(),
		Unique:     a.Unique(),
		Link:       a.Link(),
		PkRow:      a.pkRow(),
	}
}

// Values — значения endpoint; ошибка — типы Request и Response, которых нет в разделах (остальные
// значения всё равно возвращаются).
func (e *Endpoint) Values() (EndpointValues, error) {
	v := EndpointValues{Name: strcase.ToSnake(e.Name()), Method: e.Method(), Path: e.Path()}
	var errs FieldErrors
	for _, section := range Sections {
		dto, err := e.Dto(section)
		var fieldErrs FieldErrors
		if errors.As(err, &fieldErrs) {
			errs = append(errs, fieldErrs...)
		} else if err != nil {
			return v, err
		}
		if dto != nil {
			*v.dto(section) = dto.Id()
		}
	}
	for _, setting := range []struct {
		name string
		to   **int
	}{{endpointTimeoutMs, &v.TimeoutMs}, {endpointRetries, &v.Retries}} {
		n, err := parseNumber(setting.name, e.node.ValueString(setting.name))
		*setting.to, errs = n, append(errs, err...)
	}
	if len(errs) > 0 {
		return v, errs
	}

	return v, nil
}

// Values — значения поля; ошибка — неизвестный тип (значения без типа всё равно возвращаются).
func (f *Field) Values() (FieldValues, error) {
	t, err := f.Type()
	sources, header := f.Sources()
	return FieldValues{f.Section(), f.Name(), t, sources, header}, err
}
