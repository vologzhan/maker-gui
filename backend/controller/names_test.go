package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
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

// Занятое имя таблицы — 400 при строгом создании, черновик при переименовании; после этого сервис работает.
func TestEntityNameTaken(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "table"})
	otherId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": otherId, "name": "table_1"})

	code, out := a.do("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "table"})
	assert.Equal(t, http.StatusBadRequest, code, "%v", out)
	out = a.ok("PUT", "/api/entity/"+otherId, map[string]any{"name": "table"})
	assert.Equal(t, []string{"name: table 'table' already exists"}, errorsOf(out), "переименование в занятое — черновик")

	a.ok("PUT", "/api/entity/"+otherId, map[string]any{"name": "table_1"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "table_2"})
	assert.Equal(t, []any{"table", "table_1", "table_2"}, names(entitiesOf(a, serviceId), "name"))
}

// Занятое имя колонки (среди колонок и черновиков таблицы) — ошибка поля, колонка остаётся
// черновиком; свободное имя записывает её.
func TestAttributeNameTaken(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	attrPath := "/api/attribute/entity/" + entityId
	file := filepath.Join(dir, "shop/entity/product.go")

	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "aaa", "type": "text"})
	before := readFile(t, file)
	dupId := uuid.New().String()
	out := a.ok("POST", attrPath, map[string]any{"id": dupId, "name_db": "aaa", "type": "text"})
	assert.Equal(t, []string{"name_db: column 'aaa' already exists"}, errorsOf(out), "колонка с таким именем есть")
	assert.Equal(t, before, readFile(t, file))

	draftId := uuid.New().String()
	a.ok("POST", attrPath, map[string]any{"id": draftId, "name_db": "bbb"})
	out = a.ok("PUT", "/api/attribute/"+dupId, map[string]any{"name_db": "bbb", "type": "text"})
	assert.Equal(t, []string{"name_db: column 'bbb' already exists"}, errorsOf(out), "черновик с таким именем есть")

	out = a.ok("PUT", "/api/attribute/"+dupId, map[string]any{"name_db": "ccc", "type": "text"})
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Contains(t, readFile(t, file), "Ccc")
	assert.Equal(t, []any{"id", "aaa", "ccc", "bbb"}, names(list(entitiesOf(a, serviceId)[0]["attributes"]), "name_db"))
}
