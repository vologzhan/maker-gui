package controller_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// services — сервисы из GET /api/tree.
func services(a *api) []map[string]any {
	a.t.Helper()
	var out []map[string]any
	for _, s := range a.ok("GET", "/api/tree", nil)["services"].([]any) {
		out = append(out, s.(map[string]any))
	}
	return out
}

func list(v any) []map[string]any {
	var out []map[string]any
	for _, it := range v.([]any) {
		out = append(out, it.(map[string]any))
	}
	return out
}

// Дерево после создания сервиса и таблицы; переименование и удаление сервиса.
func TestTree(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	tree := a.ok("GET", "/api/tree", nil)
	assert.Equal(t, []any{"go"}, tree["templates"])
	assert.Empty(t, tree["services"])

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	svcs := services(a)
	require.Len(t, svcs, 1)
	svc := svcs[0]
	assert.Equal(t, serviceId, svc["id"])
	assert.Equal(t, "shop", svc["name"])
	assert.Equal(t, "go", svc["template"])
	assert.Equal(t, true, svc["has_entities"])
	assert.Equal(t, true, svc["has_migrations"])
	assert.Equal(t, false, svc["fixed"])
	entities := list(svc["entities"])
	require.Len(t, entities, 1)
	assert.Equal(t, "product", entities[0]["name"])
	attrs := list(entities[0]["attributes"])
	require.Len(t, attrs, 1)
	assert.Equal(t, "id", attrs[0]["name_db"])
	assert.Equal(t, "int", attrs[0]["type"])
	assert.Equal(t, true, attrs[0]["primary_key"])
	assert.Equal(t, false, attrs[0]["draft"])
	assert.Equal(t, []any{}, attrs[0]["errors"])

	a.ok("PUT", "/api/service/"+serviceId, map[string]any{"name": "store"})
	assert.Equal(t, "store", services(a)[0]["name"])

	a.ok("DELETE", "/api/service/"+serviceId, nil)
	assert.Empty(t, services(a))

	code, _ := a.do("DELETE", "/api/service/"+serviceId, nil)
	assert.Equal(t, http.StatusNotFound, code, "сервиса больше нет")
	code, _ = a.do("GET", "/api/service", nil)
	assert.NotEqual(t, http.StatusOK, code, "список сервисов заменён деревом")
}

// Сервис maker в дереве: фиксированный, с контроллерами и Dto; 403 на изменение.
func TestTreeMaker(t *testing.T) {
	a := newSelfAPI(t)

	tree := a.ok("GET", "/api/tree", nil)
	assert.Equal(t, []any{}, tree["templates"], "фиксированный набор не предлагается")
	svcs := services(a)
	require.Len(t, svcs, 1)
	svc := svcs[0]
	assert.Equal(t, true, svc["fixed"])
	assert.Equal(t, true, svc["has_api"])
	assert.Equal(t, false, svc["has_migrations"], "в наборе maker нет миграций")

	var ctl map[string]any
	for _, c := range list(svc["controllers"]) {
		if c["name"] == "dto" {
			ctl = c
		}
	}
	require.NotNil(t, ctl)
	assert.Equal(t, "/api/dto", ctl["path"])
	var create map[string]any
	for _, e := range list(ctl["endpoints"]) {
		if e["name"] == "create" {
			create = e
		}
	}
	require.NotNil(t, create)
	assert.Equal(t, "POST", create["method"])
	assert.Equal(t, "/api/dto/file/:file_id", create["full_path"])
	dto := dtoNode(a, "requests", "dto", "dto_create")
	assert.Equal(t, dto["id"], create["request_id"])
	req := list(dto["fields"])
	require.NotEmpty(t, req)
	assert.Equal(t, map[string]any{
		"id": req[0]["id"], "name": "file_id", "saved_name": "file_id", "type": "uuid", "array": false, "optional": false,
		"dto_id": nil, "from_path": true, "from_header": false, "from_body": false, "from_query": false, "header": "", "draft": false, "errors": []any{}, "source_id": nil,
	}, req[0])

	sid := svc["id"].(string)
	code, _ := a.do("PUT", "/api/service/"+sid, map[string]any{"name": "x"})
	assert.Equal(t, http.StatusForbidden, code)
	code, _ = a.do("DELETE", "/api/service/"+sid, nil)
	assert.Equal(t, http.StatusForbidden, code)
}

// Несуществующий id — 404 (геттеры репозитория).
func TestUnknownIdIsNotFound(t *testing.T) {
	a := newAPI(t, t.TempDir())
	id := uuid.New().String()
	for _, path := range []string{"/api/service/", "/api/entity/", "/api/controller/", "/api/endpoint/", "/api/dto-file/", "/api/dto/", "/api/field/", "/api/attribute/"} {
		code, out := a.do("DELETE", path+id, nil)
		assert.Equal(t, http.StatusNotFound, code, "%s: %v", path, out)
	}
	code, _ := a.do("POST", "/api/entity/service/"+id, map[string]any{"id": uuid.New().String(), "name": "x"})
	assert.Equal(t, http.StatusNotFound, code)
}

func serviceNode(a *api, id string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		if s["id"] == id {
			return s
		}
	}
	a.t.Fatalf("service %s not found in tree", id)
	return nil
}

// entitiesOf, controllersOf — таблицы и контроллеры сервиса из дерева.
func entitiesOf(a *api, serviceId string) []map[string]any {
	return list(serviceNode(a, serviceId)["entities"])
}

func controllersOf(a *api, serviceId string) []map[string]any {
	return list(serviceNode(a, serviceId)["controllers"])
}

// GET /api/tree отдаёт список типов полей: скаляры в порядке FAQ 8 и object (№21).
func TestTreeFieldTypes(t *testing.T) {
	a := newAPI(t, t.TempDir())

	out := a.ok("GET", "/api/tree", nil)
	assert.Equal(t, []any{"int", "datetime", "uuid", "string", "float", "json", "bool", "object"}, out["field_types"])
}

// У всех узлов дерева есть draft и errors; missing, error и default_name ушли (FAQ 5, 19).
func TestTreeNodesHaveDraftAndErrors(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item", "path": "/api/item"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "archive", "path": "/archive"})

	ent := entitiesOf(a, serviceId)[0]
	ctl := controllersOf(a, serviceId)[0]
	ep := list(ctl["endpoints"])[0]
	for name, node := range map[string]map[string]any{
		"service": serviceNode(a, serviceId), "entity": ent, "attribute": list(ent["attributes"])[0],
		"controller": ctl, "endpoint": ep,
	} {
		assert.Contains(t, node, "draft", name)
		assert.Contains(t, node, "errors", name)
		for _, gone := range []string{"missing", "error", "default_name"} {
			assert.NotContains(t, node, gone, name)
		}
	}
	assert.Equal(t, true, ep["draft"])
	assert.Equal(t, []any{map[string]any{"name": "method", "message": "required", "confirm": false}}, ep["errors"], "черновик endpoint без метода")
	assert.Equal(t, []any{}, ctl["errors"])
}

// errorNames — имена полей с ошибкой у узла дерева.
func errorNames(node map[string]any) []any {
	out := []any{}
	for _, e := range list(node["errors"]) {
		out = append(out, e["name"])
	}
	return out
}
