package typeconv

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/vologzhan/maker-common/strcase"
)

// FieldType — логический тип поля DTO: скаляр или DTO-тип того же контроллера (имя в snake_case).
type FieldType struct {
	Name     string `json:"name"`
	Array    bool   `json:"array"`
	Optional bool   `json:"optional"`
}

// Scalars — скалярные типы полей в порядке списка в интерфейсе (FAQ 8).
var Scalars = []string{"int", "datetime", "uuid", "string", "float", "json", "bool"}

var scalarGo = map[string]string{
	"datetime": "time.Time", "uuid": "uuid.UUID", "float": "float64", "json": "json.RawMessage",
}

var scalarTs = map[string]string{
	"int": "number", "datetime": "Time", "uuid": "Uuid", "string": "string",
	"float": "number", "json": "unknown", "bool": "boolean",
}

func IsScalar(name string) bool { return slices.Contains(Scalars, name) }

// DtoTypeName — имя типа DTO в коде (Go и TS): контроллер item, DTO tag → ItemTag.
func DtoTypeName(controller, dto string) string {
	return strcase.ToPascal(controller) + strcase.ToPascal(dto)
}

// TypeGo — базовый Go-тип поля (без * и []).
func TypeGo(name, controller string) string {
	if !IsScalar(name) {
		return DtoTypeName(controller, name)
	}
	if goType, ok := scalarGo[name]; ok {
		return goType
	}

	return name
}

// TypeTs — базовый TS-тип поля (без [] и null).
func TypeTs(name, controller string) string {
	if !IsScalar(name) {
		return DtoTypeName(controller, name)
	}

	return scalarTs[name]
}

// FromTypeGo — логическое имя типа по базовому Go-типу; dtos — имена DTO-типов контроллера.
func FromTypeGo(typeGo, controller string, dtos []string) (string, error) {
	for _, name := range Scalars {
		if TypeGo(name, controller) == typeGo {
			return name, nil
		}
	}
	for _, dto := range dtos {
		if DtoTypeName(controller, dto) == typeGo {
			return strcase.ToSnake(dto), nil
		}
	}

	return "", fmt.Errorf("unknown type '%s'", typeGo)
}

// Источники поля request и их теги в Go.
const (
	SourcePath  = "path"
	SourceQuery = "query"
	SourceBody  = "body"
)

var sourceTags = map[string]string{SourcePath: "param", SourceQuery: "query", SourceBody: "json"}

// SourceTag — тег Go для источника поля request.
func SourceTag(source string) (string, error) {
	tag, ok := sourceTags[source]
	if !ok {
		return "", fmt.Errorf("unknown source '%s'", source)
	}

	return tag, nil
}

// TagSource — источник поля request по тегу Go.
func TagSource(tag string) (string, error) {
	for source, t := range sourceTags {
		if t == tag {
			return source, nil
		}
	}

	return "", fmt.Errorf("unknown tag '%s'", tag)
}

var pathParam = regexp.MustCompile(`^:([A-Za-z0-9_\-]+)$`)

// PathParams — имена параметров пути (/:id/x/:item_id → id, item_id) в snake_case, без повторов.
func PathParams(path string) []string {
	var out []string
	for _, segment := range strings.Split(path, "/") {
		m := pathParam.FindStringSubmatch(segment)
		if m == nil {
			continue
		}
		name := strcase.ToSnake(m[1])
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}

	return out
}
