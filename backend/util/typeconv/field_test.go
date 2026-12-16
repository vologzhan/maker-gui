package typeconv

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScalarTypes(t *testing.T) {
	tests := []struct{ name, goType, tsType string }{
		{"string", "string", "string"},
		{"int", "int", "number"},
		{"float", "float64", "number"},
		{"json", "json.RawMessage", "unknown"},
		{"bool", "bool", "boolean"},
		{"uuid", "uuid.UUID", "types.Uuid"},
		{"datetime", "time.Time", "types.Time"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.goType, ScalarGo(tt.name))
		assert.Equal(t, tt.tsType, ScalarTs(tt.name))

		back, ok := ScalarByGo(tt.goType)
		assert.True(t, ok, tt.goType)
		assert.Equal(t, tt.name, back)
	}
	for _, other := range []string{"int64", "Address", "Time", ""} {
		_, ok := ScalarByGo(other)
		assert.False(t, ok, "%q не скаляр", other)
	}
}

func TestScalarList(t *testing.T) {
	assert.Equal(t, []string{"int", "datetime", "uuid", "string", "float", "json", "bool"}, Scalars)
	assert.False(t, IsScalar("int64"), "int64 больше не тип поля")
	assert.False(t, IsScalar("time"), "time переименован в datetime")
	assert.False(t, IsScalar(Object))
}

// Все 16 наборов источников: теги → разбор возвращает те же источники и заголовок.
func TestFieldTagsRoundTrip(t *testing.T) {
	for mask := range 16 {
		var sources []string
		for i, s := range SourcePriority {
			if mask&(1<<i) != 0 {
				sources = append(sources, s)
			}
		}
		tag, err := FieldTags("user_id", sources, "User-Id")
		require.NoError(t, err, tag)

		gotSources, gotHeader := ParseFieldTags(tag)
		assert.Equal(t, sources, gotSources, tag)
		wantHeader := ""
		if slices.Contains(sources, SourceHeader) {
			wantHeader = "User-Id"
		}
		assert.Equal(t, wantHeader, gotHeader, tag)

		if !slices.Contains(sources, SourceBody) {
			assert.Contains(t, tag, `json:"-"`, "без body json:\"-\"")
		}
	}
}

func TestFieldTagsExample(t *testing.T) {
	tag, err := FieldTags("user_id", SourcePriority, "")
	require.NoError(t, err)
	assert.Equal(t, `path:"user_id" header:"User-Id" query:"user_id" json:"user_id"`, tag)

	_, err = FieldTags("user_id", []string{"form"}, "")
	assert.Error(t, err)
}

func TestHeaderName(t *testing.T) {
	assert.Equal(t, "User-Id", HeaderName("user_id"))
	assert.Equal(t, "Content-Type", HeaderName("content_type"))
	assert.Equal(t, "Token", HeaderName("token"))
}

func TestTopSource(t *testing.T) {
	assert.Equal(t, SourcePath, TopSource([]string{SourceQuery, SourcePath, SourceBody}))
	assert.Equal(t, SourceHeader, TopSource([]string{SourceBody, SourceHeader}))
	assert.Equal(t, SourceBody, TopSource([]string{SourceQuery, SourceBody}))
	assert.Equal(t, "", TopSource(nil), "без источников не отправляется")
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
	assert.Equal(t, []string{"int", "float", "bool", "string", "text", "uuid", "json", "datetime", "date", "time", "fk", "ek"}, ColumnTypes)
}

// Имя, под которым поле ждёт сервис: из тегов, без них — имя Go.
func TestWireName(t *testing.T) {
	for tag, want := range map[string]string{
		`path:"user_id" json:"-"`:         "user_id",
		`path:"id" query:"q" json:"body"`: "id",
		`query:"q" json:"body,omitempty"`: "body",
		`query:"q" json:"-"`:              "q",
		`query:"q"`:                       "q",
		`header:"X-Id" json:"-"`:          "full_name",
		`header:"X-Id"`:                   "full_name",
		`header:"X-Id" json:",omitempty"`: "FullName",
		`json:"-"`:                        "full_name",
		`json:",omitempty"`:               "FullName",
		``:                                "FullName",
	} {
		assert.Equal(t, want, WireName(tag, "FullName", "full_name"), tag)
	}
}

// Правка меняет только свои теги (№49): параметры json и чужие теги остаются.
func TestKeepTags(t *testing.T) {
	all := []string{"path", "header", "query", "json"}
	for name, tt := range map[string]struct {
		old, new string
		own      []string
		want     string
	}{
		"новое поле":          {"", `json:"id"`, all, `json:"id"`},
		"чужие теги":          {`json:"id" validate:"required,oneof=a  b" form:"id"`, `json:"name"`, all, `json:"name" validate:"required,oneof=a  b" form:"id"`},
		"чужой тег впереди":   {`validate:"min=1" json:"id"`, `json:"id"`, all, `json:"id" validate:"min=1"`},
		"параметры json":      {`json:"id,omitempty,string"`, `json:"name"`, all, `json:"name,omitempty,string"`},
		"json выключен":       {`json:"id,omitempty" query:"id"`, `query:"id" json:"-"`, all, `query:"id" json:"-"`},
		"json с именем «-»":   {`json:"-,"`, `json:"id"`, all, `json:"id"`},
		"источник снят":       {`path:"id" header:"X-Id" json:"-"`, `json:"id"`, all, `json:"id"`},
		"свой только json":    {`query:"id" json:"id"`, `json:"name"`, []string{"json"}, `json:"name" query:"id"`},
		"тег внутри значения": {`example:"a json:\"x,omitempty\" b"`, `json:"id"`, all, `json:"id" example:"a json:\"x,omitempty\" b"`},
	} {
		assert.Equal(t, tt.want, KeepTags(tt.old, tt.new, tt.own), name)
	}
}
