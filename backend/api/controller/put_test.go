package controller_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var noErrors = map[string]any{"errors": []any{}}

// noLinks — ответ PUT, у которого есть окно связей: записано, выбирать нечего.
var noLinks = map[string]any{"errors": []any{}, "linked": nil}

func requiredName() map[string]any {
	return map[string]any{"errors": []any{map[string]any{"name": "name", "message": "required", "confirm": false}}}
}

// newShop — записанный сервис shop с контроллером item.
func newShop(t *testing.T, a *api) (serviceId, itemId string) {
	serviceId = uuid.New().String()
	itemId = uuid.New().String()
	assert.Equal(t, noErrors, a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"}))
	assert.Equal(t, noErrors, a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": itemId, "name": "item"}))
	return serviceId, itemId
}

// Изменение контроллера с пустым именем хранится в черновике, диск не меняется (FAQ 2, 5);
// валидное имя записывается, черновик удаляется (FAQ 6).
func TestControllerPutKeepsInvalidInDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	_, itemId := newShop(t, a)
	request := filepath.Join(dir, "shop/api/request/item.go")
	before := readFile(t, request)

	assert.Equal(t, requiredName()["errors"], a.ok("PUT", "/api/controller/"+itemId, map[string]any{"name": "", "path": "/api/item"})["errors"])
	assert.Equal(t, before, readFile(t, request))
	node := controllerNode(a, itemId)
	assert.Equal(t, "", node["name"])
	assert.Equal(t, true, node["draft"])
	assert.Equal(t, requiredName()["errors"], node["errors"])

	code, out := putLinked(a, "/api/controller/"+itemId, map[string]any{"name": "goods", "path": ""}, nil)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, noLinks, out)
	assert.FileExists(t, filepath.Join(dir, "shop/api/request/goods.go"))
	assert.NoFileExists(t, request)
	node = controllerNode(a, itemId)
	assert.Equal(t, "goods", node["name"])
	assert.Equal(t, false, node["draft"])
	assert.Equal(t, []any{}, node["errors"])
}

// Строгое создание (модалка, FAQ 11, 25): занятое имя — 400, черновика нет; без флага draft
// неверный path — тоже 400. С флагом draft — 200 и черновик с ошибкой.
func TestControllerStrictCreate(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId, _ := newShop(t, a)

	code, out := a.do("POST", "/api/controller/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "item"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []any{map[string]any{"name": "name", "message": "controller 'item' already exists"}}, out["errors"])
	code, _ = a.do("POST", "/api/controller/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "bad_path", "path": "bad"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Len(t, controllersOf(a, serviceId), 1)

	draftId := uuid.New().String()
	out = a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": draftId, "name": "item", "draft": true})
	assert.Equal(t, []any{map[string]any{"name": "name", "message": "controller 'item' already exists", "confirm": false}}, out["errors"])
	assert.Equal(t, true, controllerNode(a, draftId)["draft"])
}

// Контроллер под сервисом-черновиком — черновик даже при строгом создании (FAQ 7, 25.2);
// запись сервиса каскадом пишет и контроллер.
func TestControllerUnderServiceDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	assert.Equal(t, requiredName(), a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "", "draft": true}))
	assert.NoDirExists(t, filepath.Join(dir, "shop"))
	assert.Equal(t, true, serviceNode(a, serviceId)["draft"])

	ctlId := uuid.New().String()
	assert.Equal(t, noErrors, a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"}))
	assert.Equal(t, true, controllerNode(a, ctlId)["draft"])

	assert.Equal(t, noLinks, a.ok("PUT", "/api/service/"+serviceId, map[string]any{"name": "shop"}))
	assert.FileExists(t, filepath.Join(dir, "shop/api/request/item.go"))
	assert.Equal(t, false, serviceNode(a, serviceId)["draft"])
	assert.Equal(t, false, controllerNode(a, ctlId)["draft"])
}

// Строгое создание сервиса с занятым именем — 400, ничего не сохранено; изменение
// на занятое имя — 200 и черновик.
func TestServiceNameTaken(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId, _ := newShop(t, a)

	code, out := a.do("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "shop"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []any{map[string]any{"name": "name", "message": "service 'shop' already exists"}}, out["errors"])
	assert.Len(t, services(a), 1)

	otherId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": otherId, "name": "other"})
	out = a.ok("PUT", "/api/service/"+otherId, map[string]any{"name": "shop"})
	assert.Equal(t, []any{map[string]any{"name": "name", "message": "service 'shop' already exists", "confirm": false}}, out["errors"])
	assert.Equal(t, true, serviceNode(a, otherId)["draft"])
	assert.Equal(t, false, serviceNode(a, serviceId)["draft"])
}

// Файл изменён на диске перед каскадом: записанное остаётся, у упавшего черновика —
// ошибка без поля (пустой name), черновик переживает перечитывание.
func TestSettleStopsOnChangedOnDisk(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId, itemId := newShop(t, a)
	orderId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": orderId, "name": "order"})
	// без своих файлов Dto переименование order не ждёт выбора в окне связей
	for _, section := range []string{"requests", "responses"} {
		a.ok("DELETE", "/api/dto-file/"+apiFile(a, section, "order")["id"].(string), nil)
	}

	out := a.ok("PUT", "/api/controller/"+orderId, map[string]any{"name": "item"})
	assert.Equal(t, []any{map[string]any{"name": "name", "message": "controller 'item' already exists", "confirm": false}}, out["errors"])

	order := filepath.Join(dir, "shop/api/controller/order/di.go")
	require.NoError(t, os.WriteFile(order, []byte(readFile(t, order)+"\n// edited\n"), 0o644))

	_, out = putLinked(a, "/api/controller/"+itemId, map[string]any{"name": "goods"}, nil)
	require.Len(t, out["errors"], 1)
	assert.Equal(t, "", list(out["errors"])[0]["name"])
	assert.FileExists(t, filepath.Join(dir, "shop/api/request/goods.go"))
	assert.FileExists(t, order)

	// после перечитывания у записанных узлов новые id
	svcs := services(a)
	require.Len(t, svcs, 1)
	var failed map[string]any
	for _, c := range list(svcs[0]["controllers"]) {
		if c["name"] == "item" {
			failed = c
		}
	}
	require.NotNil(t, failed, "черновик order с именем item пережил перечитывание")
	assert.Equal(t, true, failed["draft"])
	require.Len(t, failed["errors"], 1)
	assert.Equal(t, "", list(failed["errors"])[0]["name"])
}

// Изменение несуществующего узла и создание под несуществующим сервисом — 404, черновика нет.
func TestPutUnknownIsNotFound(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId, _ := newShop(t, a)
	unknown := uuid.New().String()

	for _, req := range []struct{ method, path string }{
		{"PUT", "/api/service/" + unknown},
		{"PUT", "/api/controller/" + unknown},
		{"POST", "/api/controller/service/" + unknown},
		{"PUT", "/api/entity/" + unknown},
		{"POST", "/api/entity/service/" + unknown},
		{"PUT", "/api/attribute/" + unknown},
		{"POST", "/api/attribute/entity/" + unknown},
		{"PUT", "/api/endpoint/" + unknown},
		{"POST", "/api/endpoint/controller/" + unknown},
		{"PUT", "/api/dto/" + unknown},
		{"POST", "/api/dto/file/" + unknown},
		{"POST", "/api/dto/endpoint/" + unknown},
		{"POST", "/api/dto/name"},
		{"PUT", "/api/dto-file/" + unknown},
		{"POST", "/api/dto-file/service/" + unknown},
		{"POST", "/api/field/dto/" + unknown},
		{"PUT", "/api/field/" + unknown},
	} {
		code, out := a.do(req.method, req.path, map[string]any{"id": uuid.New().String(), "name": "x", "draft": true})
		assert.Equal(t, http.StatusNotFound, code, "%s %s: %v", req.method, req.path, out)
	}
	assert.Len(t, services(a), 1)
	assert.Len(t, controllersOf(a, serviceId), 1)
}

// Строгое создание, запись которого упала без поля (файл изменён на диске), — 400
// с ошибкой без поля, черновика нет (PLAN Р2).
func TestStrictCreateWriteFailure(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	_, _ = newShop(t, a)
	di := filepath.Join(dir, "shop/api/controller/di.go")
	require.NoError(t, os.WriteFile(di, []byte(readFile(t, di)+"\n// edited\n"), 0o644))

	svcs := services(a)
	code, out := a.do("POST", "/api/controller/service/"+svcs[0]["id"].(string), map[string]any{"id": uuid.New().String(), "name": "order"})
	assert.Equal(t, http.StatusBadRequest, code, "%v", out)
	require.Len(t, out["errors"], 1)
	assert.Equal(t, "", list(out["errors"])[0]["name"])
	assert.Equal(t, []any{"item"}, names(list(services(a)[0]["controllers"]), "name"))
}
