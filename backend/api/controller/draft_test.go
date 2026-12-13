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
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "archive", "path": "/archive"})
	file := filepath.Join(dir, "shop/backend/api/controller/item/archive.go")

	eps := list(controllerNode(a, ctlId)["endpoints"])
	require.Len(t, eps, 1)
	assert.Equal(t, epId, eps[0]["id"])
	assert.Equal(t, true, eps[0]["draft"])
	assert.Equal(t, []any{"method"}, errorNames(eps[0]))
	assert.NoFileExists(t, file)

	code, _ := a.do("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "archive", "method": "GET"})
	assert.Equal(t, http.StatusBadRequest, code, "имя занято черновиком: строгое создание отказывает")

	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive", "method": "POST", "path": "/archive"})
	eps = list(controllerNode(a, ctlId)["endpoints"])
	require.Len(t, eps, 1)
	assert.Equal(t, epId, eps[0]["id"])
	assert.Equal(t, false, eps[0]["draft"])
	assert.Equal(t, "POST", eps[0]["method"])
	assert.FileExists(t, file)

	out := a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive", "method": "", "path": "/archive"})
	assert.Equal(t, []string{"method: required"}, errorsOf(out), "очищенный метод — черновик поверх endpoint")
	assert.FileExists(t, file)
	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive", "method": "POST", "path": "/archive"})

	// путь черновика, выведенный из имени, следует за именем (FAQ 15): фронт шлёт текущий путь
	renamedId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": renamedId, "name": "copy", "path": "/copy"})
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
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": draftId, "name": "restore"})
	a.ok("DELETE", "/api/endpoint/"+draftId, nil)
	assert.Len(t, list(controllerNode(a, ctlId)["endpoints"]), 1)
}

// Поля под черновиком Dto и endpoint, который его выбрал: черновики в дереве, на диск — вместе с Dto.
func TestFieldUnderDtoDraftApi(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)
	sid := newNode(a, "/api/service", map[string]any{"name": "shop", "template": "maker"})
	ctlId := newNode(a, "/api/controller/service/"+sid, map[string]any{"name": "item"})

	dtoId, fieldId, epId := uuid.New().String(), uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/dto/file/"+apiFile(a, "requests", "item")["id"].(string), map[string]any{"draft": true, "id": dtoId, "name": ""})
	a.ok("POST", "/api/field/dto/"+dtoId, map[string]any{"draft": true, "id": fieldId, "name": "title", "type": "string", "from_body": true})
	out := a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "get", "method": "GET", "request_id": dtoId})
	assert.Equal(t, []string{"request_id: Dto is not saved"}, errorsOf(out))
	field := list(dtoNode(a, "requests", "item", "")["fields"])[0]
	assert.Equal(t, fieldId, field["id"])
	assert.Equal(t, true, field["draft"])
	assert.Equal(t, dtoId, list(controllerNode(a, ctlId)["endpoints"])[0]["request_id"])
	reqFile := filepath.Join(dir, "shop/backend/api/request/item.go")
	assert.NotContains(t, readFile(t, reqFile), "Title")

	assert.Empty(t, errorsOf(a.ok("PUT", "/api/dto/"+dtoId, map[string]any{"name": "item_get"})))
	assert.Regexp(t, "Title +string +`json:\"title\"`", readFile(t, reqFile))
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/backend/api/controller/item/get.go")), "req request.ItemGet)")
	assert.Equal(t, false, list(dtoNode(a, "requests", "item", "item_get")["fields"])[0]["draft"])
	assert.Equal(t, false, list(controllerNode(a, ctlId)["endpoints"])[0]["draft"])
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
	require.Len(t, attrs, 2)
	assert.Equal(t, true, attrs[1]["draft"])
	assert.Equal(t, []any{"type"}, errorNames(attrs[1]))
	modelFile := findFileWith(t, dir, "type Product struct")
	assert.NotContains(t, readFile(t, modelFile), "Title")

	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "title", "type": "text"})
	assert.Contains(t, readFile(t, modelFile), "Title")
	attrs = list(list(services(a)[0]["entities"])[0]["attributes"])
	assert.Equal(t, false, attrs[1]["draft"])

	draftId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": draftId, "name_db": "price"})
	a.ok("DELETE", "/api/attribute/"+draftId, nil)
	assert.Len(t, list(list(services(a)[0]["entities"])[0]["attributes"]), 2)

	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "goods"})
	assert.Equal(t, "goods", list(services(a)[0]["entities"])[0]["name"])
}

// Записанная колонка, сменённая на fk без таблицы, — черновик поверх файла (FAQ 13, 44):
// файл не меняется, в дереве черновые значения с missing; с таблицей колонка записывается и черновик снимается.
func TestFkWithoutTableIsDraftOverWrittenColumn(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "product"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "review"})
	attrId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": attrId, "name_db": "rating", "type": "int"})

	file := filepath.Join(dir, "shop/entity/review.go")
	before := readFile(t, file)

	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "rating", "type": "fk"})
	assert.Equal(t, before, readFile(t, file), "файл не меняется")
	attr := attributeNamed(a, "review", "rating")
	assert.Equal(t, "fk", attr["type"])
	assert.Equal(t, true, attr["draft"])
	assert.Equal(t, []any{"fk_table"}, errorNames(attr))

	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "rating", "type": "fk", "fk_table": "product"})
	assert.Contains(t, readFile(t, file), "maker:type_db=integer,fk=product|id")
	attr = attributeNamed(a, "review", "rating")
	assert.Equal(t, false, attr["draft"])
	assert.Equal(t, "product", attr["fk_table"])

	// удаление колонки с черновиком удаляет и колонку, и черновик
	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "rating", "type": "fk"})
	a.ok("DELETE", "/api/attribute/"+attrId, nil)
	for _, attr := range attributesOf(a, "review") {
		assert.NotEqual(t, "rating", attr["name_db"])
	}
}

// attributesOf — колонки таблицы из дерева (без проверки наличия таблицы).
func attributesOf(a *api, entity string) []map[string]any {
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] == entity {
				return list(e["attributes"])
			}
		}
	}
	return nil
}
