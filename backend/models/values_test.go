package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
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
		{"поле request пустое", FieldValues{Part: PartRequest, Name: "x"}, []string{"type", "source"}},
		{"поле request без источника", FieldValues{Part: PartRequest, Name: "x", Type: typeconv.FieldType{Name: "int"}}, []string{"source"}},
		{"поле request", FieldValues{Part: PartRequest, Name: "x", Type: typeconv.FieldType{Name: "int"}, Source: "body"}, []string{}},
		{"поле response без типа", FieldValues{Part: PartResponse, Name: "x"}, []string{"type"}},
		{"поле dto", FieldValues{Part: PartDto, Name: "x", Type: typeconv.FieldType{Name: "tag"}}, []string{}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Missing(tt.values.Validate()), tt.name)
	}
}

func TestValidateOwnErrors(t *testing.T) {
	assert.Equal(t, FieldErrors{{Name: "name", Message: "required"}}, EntityValues{Name: ""}.Validate())

	errs := FieldValues{Part: PartDto, Name: "Bad", Type: typeconv.FieldType{Name: "int"}}.Validate()
	require.Len(t, errs, 1)
	assert.Equal(t, "name", errs[0].Name)
	assert.Contains(t, errs[0].Message, "snake_case")

	assert.Empty(t, FieldValues{Part: PartDto, Name: "x", Type: typeconv.FieldType{Name: "0b7a3f4e-2c1d-4e5f-8a9b-1c2d3e4f5a6b"}}.Validate(), "тип — id черновика DTO (FAQ 15)")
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
	assert.Equal(t, []string{"name"}, fieldNames(DtoValues{Name: "Tag"}.Validate()))

	assert.Nil(t, FieldValues{Part: PartRequest, Name: "title", Type: typeconv.FieldType{Name: "string"}, Source: "body"}.Validate())
	assert.Equal(t, []string{"name", "type", "source"}, fieldNames(FieldValues{Part: PartRequest}.Validate()))
	assert.Equal(t, []string{"type", "source"}, fieldNames(FieldValues{Part: PartRequest, Name: "x", Type: typeconv.FieldType{Name: "time.Time"}, Source: "header"}.Validate()))
}

func fieldNames(errs FieldErrors) []string {
	out := []string{}
	for _, e := range errs {
		out = append(out, e.Name)
	}
	return out
}
