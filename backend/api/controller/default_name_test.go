package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// byName — узел списка с таким именем (ключ key).
func byName(t *testing.T, nodes []map[string]any, key, name string) map[string]any {
	t.Helper()
	for _, n := range nodes {
		if n[key] == name {
			return n
		}
	}
	t.Fatalf("node '%s' not found in %v", name, names(nodes, key))
	return nil
}

// Имя сервиса, таблицы (и связки m2m), контроллера и endpoint обязательно (FAQ 18, 19):
// пустое в строгом create — 400, узел не создаётся; в update — черновик с ошибкой.
func TestNameRequired(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId, ctlId, epId := uuid.New().String(), uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "user"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "tag"})
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "user"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "get", "method": "GET", "path": "/:id"})

	for _, req := range []struct {
		method, path string
		body         map[string]any
	}{
		{"POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "", "template": "go"}},
		{"POST", "/api/entity/service/" + serviceId, map[string]any{"id": uuid.New().String(), "name": ""}},
		{"POST", "/api/entity/service/" + serviceId, map[string]any{"id": uuid.New().String(), "name": "", "link_tables": []string{"user", "tag"}}},
		{"POST", "/api/controller/service/" + serviceId, map[string]any{"id": uuid.New().String(), "name": "", "path": "/api/item"}},
		{"POST", "/api/endpoint/controller/" + ctlId, map[string]any{"id": uuid.New().String(), "name": "", "method": "GET", "path": "/"}},
	} {
		code, out := a.do(req.method, req.path, req.body)
		assert.Equal(t, http.StatusBadRequest, code, "%s %s %v: %v", req.method, req.path, req.body, out)
	}

	assert.Equal(t, []any{"shop"}, names(services(a), "name"))
	assert.ElementsMatch(t, []any{"user", "tag"}, names(entitiesOf(a, serviceId), "name"))
	assert.Equal(t, []any{"user"}, names(controllersOf(a, serviceId), "name"))
	assert.Equal(t, []any{"get"}, names(list(controllerNode(a, ctlId)["endpoints"]), "name"))

	// изменение сервиса, таблицы и контроллера — черновик с ошибкой, диск не меняется (FAQ 2)
	assert.Equal(t, requiredName()["errors"], a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": ""})["errors"])
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))
	assert.Equal(t, map[string]any{"errors": requiredName()["errors"], "linked": nil}, a.ok("PUT", "/api/service/"+serviceId, map[string]any{"name": ""}))
	assert.Equal(t, requiredName()["errors"], a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "", "method": "GET", "path": "/:id"})["errors"])
	assert.Equal(t, "", list(controllerNode(a, ctlId)["endpoints"])[0]["name"])
	assert.Equal(t, requiredName()["errors"], a.ok("PUT", "/api/controller/"+ctlId, map[string]any{"name": "", "path": "/api/user"})["errors"])
	assert.DirExists(t, filepath.Join(dir, "shop/api/controller/user"))
	assert.Equal(t, "", serviceNode(a, serviceId)["name"])
	assert.Equal(t, "", controllerNode(a, ctlId)["name"])
}

// Имён по умолчанию нет (FAQ 9): колонка, файл, Dto и поле с пустым именем — черновики с ошибкой
// required; после перечитывания черновики сохраняются (FAQ 8).
func TestEmptyNamesAreDrafts(t *testing.T) {
	a := newAPI(t, t.TempDir())

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "users"})

	attrPath := "/api/attribute/entity/" + entityId
	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "text"})
	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": ""})
	attrs := list(entitiesOf(a, serviceId)[0]["attributes"])
	assert.Equal(t, []any{"id", "", ""}, names(attrs, "name_db"))

	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "user"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "list", "method": "GET", "path": "/items"})

	fileId, dtoId := apiFile(a, "responses", "user")["id"].(string), uuid.New().String()
	out := a.ok("POST", "/api/dto/file/"+fileId, map[string]any{"draft": true, "id": dtoId, "name": ""})
	assert.Equal(t, []string{"name: required"}, errorsOf(out))
	out = a.ok("POST", "/api/field/dto/"+dtoId, map[string]any{"draft": true, "id": uuid.New().String(), "name": "", "type": "int"})
	assert.Equal(t, []string{"name: required"}, errorsOf(out))
	out = a.ok("POST", "/api/dto-file/service/"+serviceId, map[string]any{"draft": true, "id": uuid.New().String(), "section": "request", "name": ""})
	assert.Equal(t, []string{"name: required"}, errorsOf(out))
	for _, path := range []string{"/api/dto/file/" + fileId, "/api/dto-file/service/" + serviceId} {
		code, _ := a.do("POST", path, map[string]any{"id": uuid.New().String(), "section": "request", "name": ""})
		assert.Equal(t, http.StatusBadRequest, code, "строгое создание без имени: %s", path)
	}

	a.ok("POST", "/api/service/reload", nil)
	sid := services(a)[0]["id"].(string)
	assert.Equal(t, []any{"id", "", ""}, names(list(entitiesOf(a, sid)[0]["attributes"]), "name_db"))
	dtos := list(apiFile(a, "responses", "user")["dtos"])
	assert.Equal(t, []any{""}, names(dtos, "name"))
	assert.Equal(t, []any{""}, names(list(dtos[0]["fields"]), "name"))
	assert.Equal(t, []any{"user", ""}, names(list(services(a)[0]["requests"]), "name"))
}

// attributeOwnerId — id таблицы по имени из дерева.
func attributeOwnerId(a *api, entity string) string {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] == entity {
				return e["id"].(string)
			}
		}
	}
	a.t.Fatalf("entity %s not found", entity)
	return ""
}

// Keep в списке правки PK (TASK п. 3, №10): имя FK-колонки прежнее, меняется только fk_column;
// часть с именем таблицы по-прежнему следует за ней: переименование цели предлагает новое имя, Keep
// меняет только fk_table.
func TestFkColumnNameKeptOnTargetRename(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	userId, profileId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": userId, "name": "user"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": profileId, "name": "profile"})
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})

	pk := attributeNamed(a, "user", "id")["id"].(string)
	pkKeep(a, pk, map[string]any{"name_db": "key", "type": "int", "primary_key": true})
	assert.Equal(t, "key", attributeNamed(a, "profile", "user_id")["fk_column"])
	assert.NotContains(t, currentMigrationUp(a), "RENAME COLUMN user_id")

	code, out := renameWith(a, userId, "account", map[string]string{"profile.user_id": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	col := attributeNamed(a, "profile", "user_id")
	assert.Equal(t, "account", col["fk_table"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/profile.go")), "fk=account|key")
}

// Имя PK по типу: при смене типа PK с именем по прежнему типу (id у int, uuid у uuid) имя
// меняется на имя по новому типу; FK на таблицу следуют за ним. Заданное вручную имя и
// переименование в той же правке не меняются.
func TestPkNameFollowsType(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	profileId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": profileId, "name": "profile"})
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})

	pk := attributeNamed(a, "user", "id")["id"].(string)
	pkKeep(a, pk, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	assert.Equal(t, "uuid", attributeNamed(a, "user", "uuid")["type"])
	assert.Equal(t, "uuid", attributeNamed(a, "profile", "user_id")["fk_column"])

	pkKeep(a, pk, map[string]any{"name_db": "uuid", "type": "int", "primary_key": true})
	assert.Equal(t, "int", attributeNamed(a, "user", "id")["type"])
	assert.Equal(t, "id", attributeNamed(a, "profile", "user_id")["fk_column"])

	// переименование в той же правке — имя из запроса
	pkKeep(a, pk, map[string]any{"name_db": "key", "type": "uuid", "primary_key": true})
	assert.Equal(t, "uuid", attributeNamed(a, "user", "key")["type"])
	// заданное вручную имя при смене типа остаётся
	pkKeep(a, pk, map[string]any{"name_db": "key", "type": "int", "primary_key": true})
	assert.Equal(t, "int", attributeNamed(a, "user", "key")["type"])
}
