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
	for _, name := range []string{"attribute", "controller", "dto", "endpoint", "entity", "field"} {
		assert.NotEmpty(t, ctls[name]["dtos"], "%s: DTO-типы не распознаны (нет маркера // dto)", name)
	}
	raw, err := json.Marshal(ctls)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "unknown type", "собственные типы maker-gui не разбираются")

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
		"create":       "POST /api/service",
		"reload":       "POST /api/service/reload",
		"update":       "PUT /api/service/:id",
		"delete":       "DELETE /api/service/:id",
		"migrate":      "POST /api/service/:id/migrate",
		"containers":   "GET /api/service/:id/containers",
		"compose_up":   "POST /api/service/:id/compose-up",
		"compose_down": "POST /api/service/:id/compose-down",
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
		want := map[string]string{
			"create": create,
			"update": "PUT /api/" + name + "/:id",
			"delete": "DELETE /api/" + name + "/:id",
		}
		if name == "attribute" {
			want["name"] = "POST /api/attribute/name"
		}
		assert.Equal(t, want, routes(ctls[name]), name)
	}
}

// Файл, изменённый вне maker-gui, не перезаписывается: ответ 409, исходники перечитаны.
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
				assert.Empty(t, f["errors"], "%s.%s.%s", name, ep, f["name"])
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
