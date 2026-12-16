package typeconv

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
)

// Object — тип поля «вложенный Dto»: какой именно, задаёт FieldType.Dto.
const Object = "object"

// FieldType — логический тип поля Dto: скаляр или object с id Dto того же раздела
// (uuid.Nil — Dto не выбран).
type FieldType struct {
	Name     string    `json:"name"`
	Dto      uuid.UUID `json:"dto_id"`
	Array    bool      `json:"array"`
	Optional bool      `json:"optional"`
}

// Scalars — скалярные типы полей в порядке списка в интерфейсе (FAQ 8).
var Scalars = []string{"int", "datetime", "uuid", "string", "float", "json", "bool"}

var scalarGo = map[string]string{
	"datetime": "time.Time", "uuid": "uuid.UUID", "float": "float64", "json": "json.RawMessage",
}

// scalarTs — TS-типы скаляров; Time и Uuid импортируются через types (Р5).
var scalarTs = map[string]string{
	"int": "number", "datetime": "types.Time", "uuid": "types.Uuid", "string": "string",
	"float": "number", "json": "unknown", "bool": "boolean",
}

func IsScalar(name string) bool { return slices.Contains(Scalars, name) }

// ScalarGo — базовый Go-тип скаляра (без * и []).
func ScalarGo(name string) string {
	if goType, ok := scalarGo[name]; ok {
		return goType
	}

	return name
}

// ScalarTs — базовый TS-тип скаляра (без [] и null).
func ScalarTs(name string) string { return scalarTs[name] }

// ScalarByGo — скаляр по базовому Go-типу; false — тип не скалярный.
func ScalarByGo(typeGo string) (string, bool) {
	for _, name := range Scalars {
		if ScalarGo(name) == typeGo {
			return name, true
		}
	}

	return "", false
}

// Источники поля request и их теги в Go.
const (
	SourcePath   = "path"
	SourceHeader = "header"
	SourceQuery  = "query"
	SourceBody   = "body"
)

// SourcePriority — источники поля от старшего к младшему (№32): старший не перезаписывается младшим.
var SourcePriority = []string{SourcePath, SourceHeader, SourceBody, SourceQuery}

// SourceFlags — источники поля отдельными флагами, как в API и интерфейсе.
type SourceFlags struct{ Path, Header, Body, Query bool }

// List — отмеченные источники в порядке SourcePriority.
func (f SourceFlags) List() []string {
	var out []string
	for i, on := range []bool{f.Path, f.Header, f.Body, f.Query} {
		if on {
			out = append(out, SourcePriority[i])
		}
	}

	return out
}

// FieldTags — теги Go поля request: path, header, query, json. Без body — json:"-" (№32).
// Для header без имени заголовка берётся имя из поля (№39).
func FieldTags(name string, sources []string, header string) (string, error) {
	for _, source := range sources {
		if !slices.Contains(SourcePriority, source) {
			return "", fmt.Errorf("unknown source '%s'", source)
		}
	}
	if header == "" {
		header = HeaderName(name)
	}

	var tags []string
	if slices.Contains(sources, SourcePath) {
		tags = append(tags, fmt.Sprintf(`path:%q`, name))
	}
	if slices.Contains(sources, SourceHeader) {
		tags = append(tags, fmt.Sprintf(`header:%q`, header))
	}
	if slices.Contains(sources, SourceQuery) {
		tags = append(tags, fmt.Sprintf(`query:%q`, name))
	}
	if slices.Contains(sources, SourceBody) {
		tags = append(tags, fmt.Sprintf(`json:%q`, name))
	} else {
		tags = append(tags, `json:"-"`)
	}

	return strings.Join(tags, " "), nil
}

var tagPair = regexp.MustCompile(`\s*([^\s:"]+):"(?:[^"\\]|\\.)*"`)

// KeepTags — теги tags поля, которые заменяют прежние old: из old остаются теги, кроме own, и параметры json
// (omitempty), если поле по-прежнему в теле.
func KeepTags(old, tags string, own []string) string {
	foreign := tagPair.ReplaceAllStringFunc(old, func(pair string) string {
		if key, _, _ := strings.Cut(strings.TrimSpace(pair), ":"); slices.Contains(own, key) {
			return ""
		}
		return pair
	})
	name := reflect.StructTag(tags).Get("json")
	if _, options, _ := strings.Cut(reflect.StructTag(old).Get("json"), ","); options != "" && name != "-" {
		tags = strings.Replace(tags, fmt.Sprintf("json:%q", name), fmt.Sprintf("json:%q", name+","+options), 1)
	}

	return strings.TrimSpace(tags + " " + strings.TrimSpace(foreign))
}

// ParseFieldTags — источники поля и имя заголовка из тегов FieldTags; незнакомые теги игнорируются.
// Источники — в порядке SourcePriority; заголовок пуст, если источника header нет.
func ParseFieldTags(tag string) ([]string, string) {
	st := reflect.StructTag(tag)
	var sources []string
	header := ""
	for _, source := range SourcePriority {
		switch source {
		case SourceHeader:
			if v, ok := st.Lookup("header"); ok {
				sources = append(sources, source)
				header = v
			}
		case SourceBody:
			if v, ok := st.Lookup("json"); ok && v != "-" {
				sources = append(sources, source)
			}
		default:
			if _, ok := st.Lookup(source); ok {
				sources = append(sources, source)
			}
		}
	}

	return sources, header
}

// WireName — имя поля в JSON и параметрах запроса по тегам: path, json, query. Без тегов в JSON уходит имя Go
// goName; у поля, которое отправляется только заголовком или никак, — name.
func WireName(tag, goName, name string) string {
	st := reflect.StructTag(tag)
	if v := st.Get(SourcePath); v != "" {
		return v
	}
	json, hasJson := st.Lookup("json")
	if json, _, _ = strings.Cut(json, ","); json != "" && json != "-" {
		return json
	}
	if v := st.Get(SourceQuery); v != "" {
		return v
	}
	if _, header := st.Lookup(SourceHeader); json == "-" || header && !hasJson {
		return name
	}

	return goName
}

// TopSource — самый приоритетный из отмеченных источников (№40); без источников — "".
func TopSource(sources []string) string {
	for _, source := range SourcePriority {
		if slices.Contains(sources, source) {
			return source
		}
	}

	return ""
}

// HeaderName — имя HTTP-заголовка по имени поля: user_id → User-Id (№33, №39).
func HeaderName(name string) string {
	parts := strings.Split(strcase.ToSnake(name), "_")
	for i, part := range parts {
		if part != "" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}

	return strings.Join(parts, "-")
}
