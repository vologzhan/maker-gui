package controller_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func names(nodes []map[string]any, key string) []any {
	var out []any
	for _, n := range nodes {
		out = append(out, n[key])
	}
	return out
}

// Имена таблиц и контроллеров в дереве — snake_case и после перечитывания
// (значение читается из имени файла или директории в kebab-case).
func TestTreeNamesAreSnakeAfterReload(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "my_orders"})
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "my_ctl"})

	a.ok("POST", "/api/service/reload", nil)
	sid := services(a)[0]["id"].(string)
	assert.Equal(t, []any{"my_orders"}, names(entitiesOf(a, sid), "name"))
	assert.Equal(t, []any{"my_ctl"}, names(controllersOf(a, sid), "name"))

	b := newAPI(t, dir)
	sid = services(b)[0]["id"].(string)
	assert.Equal(t, []any{"my_orders"}, names(entitiesOf(b, sid), "name"))
	assert.Equal(t, []any{"my_ctl"}, names(controllersOf(b, sid), "name"))
}

// Занятое имя таблицы — 409 при создании и переименовании; после отказа сервис работает.
func TestEntityNameTaken(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "table"})
	otherId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": otherId, "name": "table_1"})

	code, out := a.do("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "table"})
	assert.Equal(t, http.StatusConflict, code, "%v", out)
	code, out = a.do("PUT", "/api/entity/"+otherId, map[string]any{"name": "table"})
	assert.Equal(t, http.StatusConflict, code, "%v", out)

	a.ok("PUT", "/api/entity/"+otherId, map[string]any{"name": "table_1"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "table_2"})
	assert.Equal(t, []any{"table", "table_1", "table_2"}, names(entitiesOf(a, serviceId), "name"))
}

// Занятое имя колонки (среди колонок и черновиков таблицы) — 409.
func TestAttributeNameTaken(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	attrPath := "/api/attribute/entity/" + entityId

	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "aaa", "type_db": "text"})
	code, _ := a.do("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "aaa", "type_db": "text"})
	assert.Equal(t, http.StatusConflict, code, "колонка с таким именем есть")

	draftId := uuid.New().String()
	a.ok("POST", attrPath, map[string]any{"id": draftId, "name_db": "bbb"})
	code, _ = a.do("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "bbb", "type_db": "text"})
	assert.Equal(t, http.StatusConflict, code, "черновик с таким именем есть")
	code, _ = a.do("PUT", "/api/attribute/"+draftId, map[string]any{"name_db": "aaa", "type_db": "text"})
	assert.Equal(t, http.StatusConflict, code, "черновик не становится колонкой с занятым именем")

	a.ok("PUT", "/api/attribute/"+draftId, map[string]any{"name_db": "bbb", "type_db": "text"})
	attrs := list(entitiesOf(a, serviceId)[0]["attributes"])
	require.Len(t, attrs, 2)
	code, _ = a.do("PUT", "/api/attribute/"+attrs[1]["id"].(string), map[string]any{"name_db": "aaa", "type_db": "text"})
	assert.Equal(t, http.StatusConflict, code, "переименование в занятое имя")
	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "ccc"})
	code, _ = a.do("PUT", "/api/attribute/"+attrs[1]["id"].(string), map[string]any{"name_db": "ccc", "type_db": "text"})
	assert.Equal(t, http.StatusConflict, code, "переименование в имя черновика")
	assert.Equal(t, []any{"aaa", "bbb", "ccc"}, names(list(entitiesOf(a, serviceId)[0]["attributes"]), "name_db"))
}
