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
		{"int64", "int64", "number"},
		{"float64", "float64", "number"},
		{"bool", "bool", "boolean"},
		{"uuid", "uuid.UUID", "Uuid"},
		{"time", "time.Time", "Time"},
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
