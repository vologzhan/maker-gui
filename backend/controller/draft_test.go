package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// controllerNode — контроллер из дерева по id.
func controllerNode(a *api, id string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, c := range list(s["controllers"]) {
			if c["id"] == id {
				return c
			}
		}
	}
	a.t.Fatalf("controller %s not found in tree", id)
	return nil
}

// Endpoint без метода — черновик: в дереве draft и missing, на диске ничего;
// с методом — записывается на диск с тем же id.
func TestEndpointDraft(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "maker"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})

	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "archive", "path": "/archive"})
	file := filepath.Join(dir, "shop/backend/controller/item/archive.go")

	eps := list(controllerNode(a, ctlId)["endpoints"])
	require.Len(t, eps, 1)
	assert.Equal(t, epId, eps[0]["id"])
	assert.Equal(t, true, eps[0]["draft"])
	assert.Equal(t, []any{"method"}, eps[0]["missing"])
	assert.NoFileExists(t, file)

	code, _ := a.do("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "archive"})
	assert.Equal(t, http.StatusConflict, code, "имя занято черновиком")

	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive", "method": "POST", "path": "/archive"})
	eps = list(controllerNode(a, ctlId)["endpoints"])
	require.Len(t, eps, 1)
	assert.Equal(t, epId, eps[0]["id"])
	assert.Equal(t, false, eps[0]["draft"])
	assert.Equal(t, "POST", eps[0]["method"])
	assert.FileExists(t, file)

	code, _ = a.do("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive", "method": "", "path": "/archive"})
	assert.Equal(t, http.StatusBadRequest, code, "у настоящего endpoint метод не очистить")

	// путь черновика, выведенный из имени, следует за именем (FAQ 15): фронт шлёт текущий путь
	renamedId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": renamedId, "name": "copy", "path": "/copy"})
	a.ok("PUT", "/api/endpoint/"+renamedId, map[string]any{"name": "clone", "path": "/copy"})
	eps = list(controllerNode(a, ctlId)["endpoints"])
	require.Len(t, eps, 2)
	assert.Equal(t, "/clone", eps[1]["path"])
	a.ok("PUT", "/api/endpoint/"+renamedId, map[string]any{"name": "clone_all", "path": "/manual"})
	a.ok("PUT", "/api/endpoint/"+renamedId, map[string]any{"name": "copy_all", "path": "/manual"})
	assert.Equal(t, "/manual", list(controllerNode(a, ctlId)["endpoints"])[1]["path"], "заданный вручную путь сохраняется")
	a.ok("DELETE", "/api/endpoint/"+renamedId, nil)

	// черновик удаляется по id
	draftId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": draftId, "name": "restore"})
	a.ok("DELETE", "/api/endpoint/"+draftId, nil)
	assert.Len(t, list(controllerNode(a, ctlId)["endpoints"]), 1)
}

// Поля под черновиком endpoint: черновики в дереве, на диск — вместе с endpoint (FAQ 8).
func TestFieldUnderEndpointDraftApi(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "maker"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "get", "path": "/:id"})

	fieldId := uuid.New().String()
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"id": fieldId, "part": "request", "name": "title", "type": "string", "source": "body"})
	code, _ := a.do("POST", "/api/field/parent/"+epId, map[string]any{"id": uuid.New().String(), "part": "request", "name": "id", "type": "string", "source": "query"})
	assert.Equal(t, http.StatusConflict, code, "имя занято параметром path")

	ep := list(controllerNode(a, ctlId)["endpoints"])[0]
	request := list(ep["request"])
	require.Len(t, request, 1)
	assert.Equal(t, fieldId, request[0]["id"])
	assert.Equal(t, true, request[0]["draft"])
	reqFile := filepath.Join(dir, "shop/backend/request/item.go")
	assert.NotContains(t, readFile(t, reqFile), "Title")

	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "get", "method": "GET", "path": "/:id"})
	assert.Regexp(t, "Title +string +`json:\"title\"`", readFile(t, reqFile))
	request = list(list(controllerNode(a, ctlId)["endpoints"])[0]["request"])
	require.Len(t, request, 2)
	assert.Equal(t, "id", request[0]["name"])
	assert.Equal(t, fieldId, request[1]["id"])
	assert.Equal(t, false, request[1]["draft"])
}

// Колонка без type_db — черновик; с type_db — пишется в модель.
func TestAttributeDraftApi(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	attrId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": attrId, "name_db": "title"})
	attrs := list(list(services(a)[0]["entities"])[0]["attributes"])
	require.Len(t, attrs, 1)
	assert.Equal(t, true, attrs[0]["draft"])
	assert.Equal(t, []any{"type_db"}, attrs[0]["missing"])
	modelFile := findFileWith(t, dir, "type Product struct")
	assert.NotContains(t, readFile(t, modelFile), "Title")

	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "title", "type_db": "text"})
	assert.Contains(t, readFile(t, modelFile), "Title")
	attrs = list(list(services(a)[0]["entities"])[0]["attributes"])
	assert.Equal(t, false, attrs[0]["draft"])

	draftId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": draftId, "name_db": "price"})
	a.ok("DELETE", "/api/attribute/"+draftId, nil)
	assert.Len(t, list(list(services(a)[0]["entities"])[0]["attributes"]), 1)

	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "goods"})
	assert.Equal(t, "goods", list(services(a)[0]["entities"])[0]["name"])
}
