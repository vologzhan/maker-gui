package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
		{"поле request без источника", FieldValues{Part: PartRequest, Type: typeconv.FieldType{Name: "int"}}, []string{"source"}},
		{"поле request", FieldValues{Part: PartRequest, Type: typeconv.FieldType{Name: "int"}, Source: "body"}, []string{}},
		{"поле response без типа", FieldValues{Part: PartResponse}, []string{"type"}},
		{"поле dto", FieldValues{Part: PartDto, Type: typeconv.FieldType{Name: "tag"}}, []string{}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, tt.values.Missing(), tt.name)
	}
}
