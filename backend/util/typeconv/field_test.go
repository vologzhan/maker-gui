package typeconv

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFieldTypes(t *testing.T) {
	tests := []struct{ name, goType, tsType string }{
		{"string", "string", "string"},
		{"int", "int", "number"},
		{"float", "float64", "number"},
		{"json", "json.RawMessage", "unknown"},
		{"bool", "bool", "boolean"},
		{"uuid", "uuid.UUID", "Uuid"},
		{"datetime", "time.Time", "Time"},
		{"tag", "ItemTag", "ItemTag"},
		{"tag_group", "ItemTagGroup", "ItemTagGroup"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.goType, TypeGo(tt.name, "item"))
			assert.Equal(t, tt.tsType, TypeTs(tt.name, "item"))

			back, err := FromTypeGo(tt.goType, "item", []string{"tag", "TagGroup"})
			require.NoError(t, err)
			assert.Equal(t, tt.name, back)
		})
	}

	_, err := FromTypeGo("Controller", "item", []string{"tag"})
	assert.EqualError(t, err, "unknown type 'Controller'")
	_, err = FromTypeGo("ItemTag", "other", []string{"tag"})
	assert.Error(t, err, "имя Go-типа DTO содержит имя контроллера")
}

func TestScalarList(t *testing.T) {
	assert.Equal(t, []string{"int", "datetime", "uuid", "string", "float", "json", "bool"}, Scalars)
	assert.False(t, IsScalar("int64"), "int64 больше не тип поля")
	assert.False(t, IsScalar("time"), "time переименован в datetime")
	_, err := FromTypeGo("int64", "item", nil)
	assert.Error(t, err, "поле int64 читается с ошибкой типа")
}

func TestSourceTags(t *testing.T) {
	for source, tag := range map[string]string{"path": "param", "query": "query", "body": "json"} {
		got, err := SourceTag(source)
		require.NoError(t, err)
		assert.Equal(t, tag, got)

		back, err := TagSource(tag)
		require.NoError(t, err)
		assert.Equal(t, source, back)
	}

	_, err := SourceTag("header")
	assert.Error(t, err)
	_, err = TagSource("form")
	assert.Error(t, err)
}

func TestPathParams(t *testing.T) {
	tests := map[string][]string{
		"":                     nil,
		"/list":                nil,
		"/:id":                 {"id"},
		"/:id/x/:item_id":      {"id", "item_id"},
		"/service/:service-id": {"service_id"},
		"/:id/:id":             {"id"},
		"/a:b/:":               nil,
	}
	for path, want := range tests {
		assert.Equal(t, want, PathParams(path), path)
	}
}

func TestParseColumnType(t *testing.T) {
	tests := map[string]ColumnType{
		"varchar(64)":      {Name: "string", Length: 64},
		"varchar(255)":     {Name: "string", Length: 255},
		"integer":          {Name: "int"},
		"serial":           {Name: "int"},
		"int":              {Name: "int"},
		"boolean":          {Name: "bool"},
		"bool":             {Name: "bool"},
		"jsonb":            {Name: "json"},
		"json":             {Name: "json"},
		"timestamp(0)":     {Name: "datetime"},
		"double precision": {Name: "float"},
		"uuid":             {Name: "uuid"},
		"date":             {Name: "date"},
		"time":             {Name: "time"},
		"text":             {Name: "text"},
		"":                 {},
	}
	for db, want := range tests {
		got, err := ParseColumnType(db)
		require.NoError(t, err, db)
		assert.Equal(t, want, got, db)
	}

	_, err := ParseColumnType("bigint")
	assert.EqualError(t, err, "unknown type 'bigint'")
}

func TestColumnTypeDb(t *testing.T) {
	assert.Equal(t, "serial", ColumnType{Name: "int"}.Db(true))
	assert.Equal(t, "integer", ColumnType{Name: "int"}.Db(false))
	assert.Equal(t, "varchar(255)", ColumnType{Name: "string"}.Db(false), "длина по умолчанию 255")
	assert.Equal(t, "varchar(64)", ColumnType{Name: "string", Length: 64}.Db(false))
	assert.Equal(t, "timestamp(0)", ColumnType{Name: "datetime"}.Db(false))
	assert.Equal(t, "double precision", ColumnType{Name: "float"}.Db(false))
	assert.Equal(t, "jsonb", ColumnType{Name: "json"}.Db(false))
	assert.Equal(t, "boolean", ColumnType{Name: "bool"}.Db(false))
	assert.Equal(t, "", ColumnType{}.Db(false))

	assert.Equal(t, "time.Time", ColumnType{Name: "date"}.Go())
	assert.Equal(t, "time.Time", ColumnType{Name: "time"}.Go())
	assert.Equal(t, "string", ColumnType{Name: "text"}.Go())
	assert.Equal(t, "uuid.UUID", ColumnType{Name: "uuid"}.Go())
	assert.Equal(t, "float64", ColumnType{Name: "float"}.Go())
	assert.Equal(t, "", ColumnType{}.Go())
}

func TestColumnTypes(t *testing.T) {
	assert.Equal(t, []string{"int", "float", "bool", "string", "text", "uuid", "json", "datetime", "date", "time", "fk"}, ColumnTypes)
}
