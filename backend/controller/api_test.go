package controller_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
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
	"github.com/vologzhan/maker-common/strcase"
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
func newSelfAPI(t *testing.T) *api {
	tpl, err := template.New(os.DirFS("../../templates"), "maker")
	require.NoError(t, err)
	self, err := filepath.Abs("../..")
	require.NoError(t, err)
	mak, err := maker.New(tpl, filepath.Dir(self))
	require.NoError(t, err)

	server := echo.New()
	controller.New(server, models.TemplateSet{
		Name: "maker", Template: tpl, Node: mak, Only: filepath.Base(self),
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
	services(a)

	// модели БД
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	code, out := a.do("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "Bad Name", "type": "text"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, out["message"], "snake_case")

	entities := entitiesOf(a, serviceId)
	require.Len(t, entities, 1)
	assert.Equal(t, "product", entities[0]["name"])
	assert.Len(t, entities[0]["attributes"], 1)

	// контроллеры
	assert.Empty(t, controllersOf(a, serviceId))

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

	ctls := controllersOf(a, serviceId)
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

	a.ok("PUT", "/api/controller/"+ctlId, map[string]any{"name": "goods", "path": "/api/goods"})
	assert.DirExists(t, filepath.Join(dir, "shop-service/http/controller/goods"))

	// новый экземпляр движка читает то, что записано на диск
	b := newAPI(t, dir)
	svcs := services(b)
	require.Len(t, svcs, 1)
	sid := svcs[0]["id"].(string)
	ctls = controllersOf(b, sid)
	require.Len(t, ctls, 1)
	assert.Equal(t, "goods", ctls[0]["name"])
	assert.Len(t, ctls[0]["endpoints"], 2)

	// удаление
	reread := ctls[0]["endpoints"].([]any)[1].(map[string]any)
	b.ok("DELETE", "/api/endpoint/"+reread["id"].(string), nil)
	b.ok("DELETE", "/api/controller/"+ctls[0]["id"].(string), nil)
	assert.Empty(t, controllersOf(b, sid))
	assert.NoDirExists(t, filepath.Join(dir, "shop-service/http/controller/goods"))
}

// Контроллеры maker-gui читаются по шаблонам templates/maker из настоящего кода.
func TestSelfControllers(t *testing.T) {
	a := newSelfAPI(t)

	svcs := services(a)
	require.Len(t, svcs, 1)
	svc := svcs[0]
	assert.Equal(t, "maker", svc["template"])
	assert.Equal(t, false, svc["has_entities"])
	assert.NotContains(t, svc, "route_paths")
	assert.NotContains(t, svc, "shared_types")

	sid := svc["id"].(string)
	ctls := map[string]map[string]any{}
	for _, c := range controllersOf(a, sid) {
		ctls[c["name"].(string)] = c
	}

	for _, name := range []string{"attribute", "controller", "dto", "endpoint", "entity", "field", "service", "tree"} {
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
		"create": "POST /api/entity/service/:service_id",
		"delete": "DELETE /api/entity/:id",
		"update": "PUT /api/entity/:id",
	}, routes(ctls["entity"]))
	assert.Equal(t, map[string]string{
		"create":     "POST /api/service",
		"reload":     "POST /api/service/reload",
		"update":     "PUT /api/service/:id",
		"delete":     "DELETE /api/service/:id",
		"migrate":    "POST /api/service/:id/migrate",
		"containers": "GET /api/service/:id/containers",
		"compose_up": "POST /api/service/:id/compose-up",
	}, routes(ctls["service"]))
	assert.Equal(t, map[string]string{
		"create": "POST /api/dto/controller/:controller_id",
		"update": "PUT /api/dto/:id",
		"delete": "DELETE /api/dto/:id",
	}, routes(ctls["dto"]))
	assert.Equal(t, map[string]string{
		"create": "POST /api/field/parent/:parent_id",
		"update": "PUT /api/field/:id",
		"delete": "DELETE /api/field/:id",
	}, routes(ctls["field"]))
	assert.Equal(t, map[string]string{"get": "GET /api/tree"}, routes(ctls["tree"]))
	for name, create := range map[string]string{
		"attribute":  "POST /api/attribute/entity/:entity_id",
		"controller": "POST /api/controller/service/:service_id",
		"endpoint":   "POST /api/endpoint/controller/:controller_id",
	} {
		assert.Equal(t, map[string]string{
			"create": create,
			"update": "PUT /api/" + name + "/:id",
			"delete": "DELETE /api/" + name + "/:id",
		}, routes(ctls[name]), name)
	}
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

	svcs := services(a)
	require.Len(t, svcs, 1)
	sid := svcs[0]["id"].(string)
	ctls := controllersOf(a, sid)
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

// Все контроллеры maker-gui созданы maker'ом: у каждого endpoint есть ключ в TS-файле
// контроллера, и каждое поле Go-request прочитано как поле дерева.
func TestSelfSourcesComplete(t *testing.T) {
	a := newSelfAPI(t)
	svc := services(a)[0]

	for _, c := range list(svc["controllers"]) {
		name := c["name"].(string)
		ts := readFile(t, filepath.Join("../../frontend/src/api/controller", name+".ts"))
		structs := goStructFields(t, filepath.Join("../request", name+".go"))

		for _, e := range list(c["endpoints"]) {
			ep := e["name"].(string)
			assert.Contains(t, ts, "\n  "+strcase.ToCamel(ep)+": (req: request.", "%s.%s: ключ в TS", name, ep)

			var read []string
			for _, f := range list(e["request"]) {
				assert.Empty(t, f["error"], "%s.%s.%s", name, ep, f["name"])
				read = append(read, strcase.ToPascal(f["name"].(string)))
			}
			goName := strcase.ToPascal(name) + strcase.ToPascal(ep)
			require.Contains(t, structs, goName)
			assert.Equal(t, structs[goName], read, "%s: поля Go-request", goName)
		}
	}
}

// goStructFields — имена полей struct Go-файла по имени типа.
func goStructFields(t *testing.T, path string) map[string][]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)

	out := map[string][]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := spec.Type.(*ast.StructType)
		if !ok {
			return true
		}
		var fields []string
		for _, f := range st.Fields.List {
			for _, id := range f.Names {
				fields = append(fields, id.Name)
			}
		}
		out[spec.Name.Name] = fields
		return true
	})
	return out
}
