package controller_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Имя длиннее, чем допускает файловая система, а у таблицы и колонки — Postgres, — ошибка поля: файлы не меняются, id прежние.
func TestRenameTooLongName(t *testing.T) {
	a := newAPI(t, t.TempDir())
	newServiceWithEndpoint(t, a)
	serviceId := services(a)[0]["id"].(string)
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "post"})
	controller := list(services(a)[0]["controllers"])[0]
	endpoint := list(controller["endpoints"])[0]
	long := strings.Repeat("a", 241)
	want := []string{"name: name is too long: 241 characters, at most 240 allowed"}
	wantDb := func(field string) []string {
		return []string{field + ": name is too long: 64 characters, at most 63 allowed"}
	}

	assert.Equal(t, wantDb("name"), errorsOf(a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": long[:64]})))
	assert.Equal(t, want, errorsOf(a.ok("PUT", "/api/endpoint/"+endpoint["id"].(string), map[string]any{"name": long, "method": endpoint["method"], "path": endpoint["path"]})))
	assert.Equal(t, want, errorsOf(a.ok("PUT", "/api/controller/"+controller["id"].(string), map[string]any{"name": long, "path": controller["path"]})))
	assert.Equal(t, want, errorsOf(a.ok("PUT", "/api/service/"+serviceId, map[string]any{"name": long})))

	entity := list(services(a)[0]["entities"])[0]
	assert.Equal(t, entityId, entity["id"])
	assert.Equal(t, "post", entity["saved_name"])
	assert.Empty(t, errorsOf(a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": long[:63]})))
	column := map[string]any{"id": uuid.New().String(), "name_db": long[:64], "type": "int", "draft": true}
	assert.Equal(t, wantDb("name_db"), errorsOf(a.ok("POST", "/api/attribute/entity/"+entityId, column)))
}
