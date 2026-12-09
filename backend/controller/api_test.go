package controller_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/controller"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker/template"
)

type api struct {
	t      *testing.T
	server *echo.Echo
}

func newAPI(t *testing.T, dir string) *api {
	tpl, err := template.New(os.DirFS("../../templates"), "go")
	require.NoError(t, err)
	mak, err := maker.New(tpl, dir)
	require.NoError(t, err)

	server := echo.New()
	controller.New(server, models.TemplateSet{Name: "go", Template: tpl, Node: mak, SharedTypes: true, SrcDir: dir})

	return &api{t, server}
}

// newSelfAPI — API над исходниками самого maker-gui (набор шаблонов maker).
func newSelfAPI(t *testing.T, readOnly bool) *api {
	tpl, err := template.New(os.DirFS("../../templates"), "maker")
	require.NoError(t, err)
	self, err := filepath.Abs("../..")
	require.NoError(t, err)
	mak, err := maker.New(tpl, filepath.Dir(self))
	require.NoError(t, err)

	server := echo.New()
	controller.New(server, models.TemplateSet{
		Name: "maker", Template: tpl, Node: mak, Only: filepath.Base(self), ReadOnly: readOnly,
	})

	return &api{t, server}
}

func (a *api) do(method, path string, body any) (int, map[string]any) {
	a.t.Helper()

	var reader *strings.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(a.t, err)
		reader = strings.NewReader(string(b))
	} else {
		reader = strings.NewReader("")
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	a.server.ServeHTTP(rec, req)

	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)

	return rec.Code, out
}

func (a *api) ok(method, path string, body any) map[string]any {
	a.t.Helper()
	code, out := a.do(method, path, body)
	require.Equal(a.t, http.StatusOK, code, "%s %s: %v", method, path, out)
	return out
}

func items(out map[string]any) []map[string]any {
	var res []map[string]any
	for _, it := range out["items"].([]any) {
		res = append(res, it.(map[string]any))
	}
	return res
}

func TestApi(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("GET", "/api/service", nil)

	// модели БД
	a.ok("GET", "/api/entity/service/"+serviceId, nil)
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name_db": "product", "name_plural": "products"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "id", "type_db": "serial", "primary_key": true})

	code, out := a.do("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "Bad Name", "type_db": "text"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, out["message"], "snake_case")

	entities := items(a.ok("GET", "/api/entity/service/"+serviceId, nil))
	require.Len(t, entities, 1)
	assert.Equal(t, "product", entities[0]["name_db"])
	assert.Len(t, entities[0]["attributes"], 1)

	// контроллеры
	assert.Empty(t, items(a.ok("GET", "/api/controller/service/"+serviceId, nil)))

	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "product"})
	code, _ = a.do("POST", "/api/controller/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "product"})
	assert.Equal(t, http.StatusConflict, code)

	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "get_active", "method": "GET"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "archive", "method": "POST"})

	code, out = a.do("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "archive", "method": "POST"})
	assert.Equal(t, http.StatusConflict, code)
	assert.Contains(t, out["message"], "already exists")

	code, _ = a.do("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "x", "method": "FETCH"})
	assert.Equal(t, http.StatusBadRequest, code)

	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "get_all", "method": "POST"})

	ctls := items(a.ok("GET", "/api/controller/service/"+serviceId, nil))
	require.Len(t, ctls, 1)
	assert.Equal(t, "product", ctls[0]["name"])
	eps := ctls[0]["endpoints"].([]any)
	require.Len(t, eps, 2)
	first := eps[0].(map[string]any)
	assert.Equal(t, "get_all", first["name"])
	assert.Equal(t, "POST", first["method"])
	assert.Equal(t, "/get-all", first["path"])
	assert.Equal(t, "/api/product/get-all", first["full_path"])

	assert.FileExists(t, filepath.Join(dir, "shop-service/http/controller/product/get-all.go"))
	assert.NoFileExists(t, filepath.Join(dir, "shop-service/http/controller/product/get-active.go"))

	a.ok("PUT", "/api/controller/"+ctlId, map[string]any{"name": "goods"})
	assert.DirExists(t, filepath.Join(dir, "shop-service/http/controller/goods"))

	// новый экземпляр движка читает то, что записано на диск
	b := newAPI(t, dir)
	services := items(b.ok("GET", "/api/service", nil))
	require.Len(t, services, 1)
	sid := services[0]["id"].(string)
	ctls = items(b.ok("GET", "/api/controller/service/"+sid, nil))
	require.Len(t, ctls, 1)
	assert.Equal(t, "goods", ctls[0]["name"])
	assert.Len(t, ctls[0]["endpoints"], 2)

	// удаление
	reread := ctls[0]["endpoints"].([]any)[1].(map[string]any)
	b.ok("DELETE", "/api/endpoint/"+reread["id"].(string), nil)
	b.ok("DELETE", "/api/controller/"+ctls[0]["id"].(string), nil)
	assert.Empty(t, items(b.ok("GET", "/api/controller/service/"+sid, nil)))
	assert.NoDirExists(t, filepath.Join(dir, "shop-service/http/controller/goods"))
}

// Контроллеры maker-gui читаются по шаблонам templates/maker из настоящего кода.
func TestSelfControllers(t *testing.T) {
	a := newSelfAPI(t, true)

	services := items(a.ok("GET", "/api/service", nil))
	require.Len(t, services, 1)
	svc := services[0]
	assert.Equal(t, "maker", svc["template"])
	assert.Equal(t, true, svc["read_only"])
	assert.Equal(t, false, svc["entities"])
	assert.Equal(t, true, svc["route_paths"])

	sid := svc["id"].(string)
	ctls := map[string]map[string]any{}
	for _, c := range items(a.ok("GET", "/api/controller/service/"+sid, nil)) {
		ctls[c["name"].(string)] = c
	}

	for _, name := range []string{"attribute", "controller", "endpoint", "entity", "service", "template"} {
		require.Contains(t, ctls, name)
		assert.Equal(t, "/api/"+name, ctls[name]["path"])
	}

	routes := func(c map[string]any) map[string]string {
		out := map[string]string{}
		for _, e := range c["endpoints"].([]any) {
			e := e.(map[string]any)
			out[e["name"].(string)] = e["method"].(string) + " " + e["full_path"].(string)
		}
		return out
	}

	assert.Equal(t, map[string]string{
		"list":   "GET /api/entity/service/:service-id",
		"create": "POST /api/entity/service/:service-id",
		"delete": "DELETE /api/entity/:id",
		"update": "PUT /api/entity/:id",
	}, routes(ctls["entity"]))
	assert.Equal(t, map[string]string{"tree": "GET /api/template"}, routes(ctls["template"]))
	assert.Equal(t, map[string]string{
		"list":   "GET /api/service",
		"create": "POST /api/service",
		"reload": "POST /api/service/reload",
	}, routes(ctls["service"]))

	code, out := a.do("POST", "/api/controller/service/"+sid, map[string]any{"id": uuid.New().String(), "name": "x"})
	assert.Equal(t, http.StatusForbidden, code, "%v", out)
}

// Файл, изменённый вне maker-gui, не перезаписывается: ответ 409, исходники перечитаны.
func TestChangedOnDisk(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "product"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "get_active", "method": "GET"})

	reqFile := filepath.Join(dir, "shop-service/http/request/product.go")
	edited := strings.Replace(readFile(t, reqFile), "type GetActive struct {\n", "type GetActive struct {\n\tLimit int\n", 1)
	require.NoError(t, os.WriteFile(reqFile, []byte(edited), 0o644))

	code, out := a.do("PUT", "/api/endpoint/"+epId, map[string]any{"name": "get_all", "method": "GET"})
	assert.Equal(t, http.StatusConflict, code, "%v", out)
	assert.Equal(t, edited, readFile(t, reqFile), "правка вне maker-gui сохранена")
	assert.NoFileExists(t, filepath.Join(dir, "shop-service/http/controller/product/get-all.go"), "ничего не записано")

	// старые идентификаторы недействительны, список читается заново
	code, _ = a.do("PUT", "/api/endpoint/"+epId, map[string]any{"name": "get_all", "method": "GET"})
	assert.NotEqual(t, http.StatusOK, code)

	services := items(a.ok("GET", "/api/service", nil))
	require.Len(t, services, 1)
	sid := services[0]["id"].(string)
	ctls := items(a.ok("GET", "/api/controller/service/"+sid, nil))
	require.Len(t, ctls, 1)
	ep := ctls[0]["endpoints"].([]any)[0].(map[string]any)

	a.ok("PUT", "/api/endpoint/"+ep["id"].(string), map[string]any{"name": "get_all", "method": "GET"})
	assert.Contains(t, readFile(t, reqFile), "type GetAll struct {\n\tLimit int\n}")

	a.ok("POST", "/api/service/reload", nil)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}
