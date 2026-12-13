package models

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

func TestMissing(t *testing.T) {
	tests := []struct {
		name   string
		values DraftValues
		want   []string
	}{
		{"колонка без типа", AttributeValues{NameDb: "title"}, []string{"type"}},
		{"колонка", AttributeValues{NameDb: "title", Type: typeconv.ColumnType{Name: "text"}}, []string{}},
		{"endpoint без метода", EndpointValues{Name: "list"}, []string{"method"}},
		{"endpoint", EndpointValues{Name: "list", Method: "GET"}, []string{}},
		{"поле пустое", FieldValues{Section: SectionRequest, Name: "x"}, []string{"type"}},
		{"поле без источников", FieldValues{Section: SectionRequest, Name: "x", Type: typeconv.FieldType{Name: "int"}}, []string{}},
		{"object без Dto", FieldValues{Section: SectionResponse, Name: "x", Type: typeconv.FieldType{Name: typeconv.Object}}, []string{"dto_id"}},
		{"object", FieldValues{Section: SectionResponse, Name: "x", Type: typeconv.FieldType{Name: typeconv.Object, Dto: uuid.New()}}, []string{}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Missing(tt.values.Validate()), tt.name)
	}
}

func TestValidateOwnErrors(t *testing.T) {
	assert.Equal(t, FieldErrors{{Name: "name", Message: "required"}}, EntityValues{Name: ""}.Validate())

	errs := FieldValues{Name: "Bad", Type: typeconv.FieldType{Name: "int"}}.Validate()
	require.Len(t, errs, 1)
	assert.Equal(t, "name", errs[0].Name)
	assert.Contains(t, errs[0].Message, "snake_case")
}

// Имя сервиса — kebab-case (FAQ 5, 37): service, service-1; пустое — ошибка (FAQ 19).
func TestServiceNameIsKebab(t *testing.T) {
	for name, ok := range map[string]bool{
		"service":    true,
		"service-1":  true,
		"shop-2-api": true,
		"service_1":  false,
		"Service":    false,
		"-service":   false,
		"service-":   false,
		"1service":   false,
		"":           false, // имени по умолчанию нет (FAQ 19)
	} {
		assert.Equal(t, ok, ServiceValues{Name: name}.Validate() == nil, "%q", name)
	}
}

// Контроллер: имя обязательно, snake_case; path пустой или как /items/:id.
func TestControllerValues(t *testing.T) {
	assert.Nil(t, ControllerValues{Name: "item"}.Validate())
	assert.Nil(t, ControllerValues{Name: "item", Path: "/api/item"}.Validate())
	assert.Equal(t, FieldErrors{{Name: "path", Message: "'api' must be empty or like /items/:id"}}, ControllerValues{Name: "item", Path: "api"}.Validate())
	for _, name := range []string{"index", "request", "response", "call"} {
		assert.Equal(t, FieldErrors{{Name: "name", Message: "'" + name + "' is reserved"}}, ControllerValues{Name: name}.Validate())
	}
	assert.Equal(t, FieldErrors{{Name: "name", Message: RequiredMessage}}, ControllerValues{Path: "/api/item"}.Validate())
}

// Колонка: имя обязательно (FAQ 9), snake_case; таблица: имя обязательно, целей связки — ровно две.
func TestTableValues(t *testing.T) {
	assert.Equal(t, FieldErrors{{Name: "name_db", Message: RequiredMessage}}, AttributeValues{Type: typeconv.ColumnType{Name: "text"}}.Validate())
	assert.Equal(t, "name_db", AttributeValues{NameDb: "Title", Type: typeconv.ColumnType{Name: "text"}}.Validate()[0].Name)
	assert.Nil(t, AttributeValues{NameDb: "title", Type: typeconv.ColumnType{Name: "text"}}.Validate())

	assert.Nil(t, EntityValues{Name: "post_tag", LinkTables: []string{"post", "tag"}}.Validate())
	assert.Equal(t, FieldErrors{{Name: "link_tables", Message: "many-to-many table needs exactly 2 tables"}}, EntityValues{Name: "x", LinkTables: []string{"post"}}.Validate())
	assert.Equal(t, "name", EntityValues{Name: "Product"}.Validate()[0].Name)
}

// Endpoint, DTO-тип и поле: имя обязательно (FAQ 9), форматы — ошибки полей (FAQ 18).
func TestApiValues(t *testing.T) {
	assert.Nil(t, EndpointValues{Name: "archive", Method: "POST", Path: "/:id"}.Validate())
	assert.Equal(t, []string{"name", "method"}, fieldNames(EndpointValues{}.Validate()))
	assert.Equal(t, []string{"method", "path"}, fieldNames(EndpointValues{Name: "archive", Method: "FETCH", Path: "no-slash"}.Validate()))

	assert.Equal(t, FieldErrors{{Name: "name", Message: RequiredMessage}}, DtoValues{}.Validate())
	assert.Nil(t, DtoValues{Name: "UserTag"}.Validate(), "запись приводится к snake_case (№43)")
	assert.Equal(t, []string{"name"}, fieldNames(DtoValues{Name: "1tag"}.Validate()))

	assert.Nil(t, DtoFileValues{Name: "userProfile"}.Validate())
	assert.Equal(t, FieldErrors{{Name: "name", Message: RequiredMessage}}, DtoFileValues{}.Validate())
	assert.Equal(t, FieldErrors{{Name: "name", Message: "'index' is reserved"}}, DtoFileValues{Name: "Index"}.Validate())
	assert.Equal(t, []string{"name"}, fieldNames(DtoFileValues{Name: strings.Repeat("a", maxFileName+1)}.Validate()))

	field := func(section Section, typ string, sources []string, header string) []string {
		return fieldNames(FieldValues{section, "title", typeconv.FieldType{Name: typ}, sources, header}.Validate())
	}
	assert.Empty(t, field(SectionRequest, "string", []string{"path", "header", "body", "query"}, "X-Title"))
	assert.Empty(t, field(SectionRequest, "string", []string{"header"}, ""), "пустой заголовок — из имени поля (№39)")
	assert.Empty(t, field(SectionRequest, "string", []string{"body"}, "`"), "без header имя заголовка не используется")
	assert.Equal(t, []string{"header"}, field(SectionRequest, "string", []string{"header"}, "X`Title"))
	assert.Equal(t, []string{"header"}, field(SectionRequest, "string", []string{"header"}, "X'Title"))
	assert.Equal(t, []string{"type", "sources"}, field(SectionRequest, "time.Time", []string{"form"}, ""))
	assert.Equal(t, []string{"sources"}, field(SectionResponse, "string", []string{"body"}, ""))
}

// Имя Dto и файла — в записи, которая переживает перечитывание с диска (№43, №48).
func TestSnakeName(t *testing.T) {
	for in, want := range map[string]string{
		"userProfile": "user_profile", "UserProfile": "user_profile", "user_profile": "user_profile",
		"UserDTO": "user_dto", "user_create_2": "user_create2", "": "",
	} {
		got := SnakeName(in)
		assert.Equal(t, want, got, in)
		assert.Equal(t, got, SnakeName(got), in)
	}
}

func fieldNames(errs FieldErrors) []string {
	out := []string{}
	for _, e := range errs {
		out = append(out, e.Name)
	}
	return out
}
