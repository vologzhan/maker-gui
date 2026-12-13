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
	"regexp"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/api/controller"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker/template"
)

type api struct {
	t      *testing.T
	server *echo.Echo
}

func newAPI(t *testing.T, dir string) *api {
	return newTemplateAPI(t, "go", models.TemplateSet{SrcDir: dir}, dir)
}

// newSelfAPI — API над исходниками самого maker-gui (набор шаблонов maker).
func newSelfAPI(t *testing.T) *api {
	self, err := filepath.Abs("../../..")
	require.NoError(t, err)
	return newOnlyAPI(t, self)
}

// newOnlyAPI — API над одним сервисом набора maker: maker-gui или его копией.
func newOnlyAPI(t *testing.T, self string) *api {
	return newTemplateAPI(t, "maker", selfSet(self), filepath.Dir(self))
}

func selfSet(self string) models.TemplateSet {
	return models.TemplateSet{SrcDir: filepath.Dir(self), Only: filepath.Base(self)}
}

// newTemplateAPI — API над папкой dir с шаблоном name; остальное о наборе — в set.
func newTemplateAPI(t *testing.T, name string, set models.TemplateSet, dir string) *api {
	t.Helper()
	server := echo.New()
	controller.New(server, newRepositories(t, name, set, dir))

	return &api{t, server}
}

func newRepositories(t *testing.T, name string, set models.TemplateSet, dir string) *repository.Repositories {
	t.Helper()
	tpl, err := template.New(os.DirFS("../../../templates"), name)
	require.NoError(t, err)
	mak, err := maker.New(tpl, dir)
	require.NoError(t, err)
	set.Name, set.Template, set.Node = name, tpl, mak

	return repository.New(set)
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
	// без данных в ответе — 204 (№8)
	require.Contains(a.t, []int{http.StatusOK, http.StatusNoContent}, code, "%s %s: %v", method, path, out)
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
	raw, err := json.Marshal(svc)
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
		"create":              "POST /api/dto/file/:file_id",
		"create_for_endpoint": "POST /api/dto/endpoint/:endpoint_id",
		"name":                "POST /api/dto/name",
		"update":              "PUT /api/dto/:id",
		"delete":              "DELETE /api/dto/:id",
	}, routes(ctls["dto"]))
	assert.Equal(t, map[string]string{
		"create": "POST /api/dto-file/service/:service_id",
		"update": "PUT /api/dto-file/:id",
		"delete": "DELETE /api/dto-file/:id",
	}, routes(ctls["dto_file"]))
	assert.Equal(t, map[string]string{
		"create": "POST /api/field/dto/:parent_id",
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

// Все Dto и endpoint maker-gui созданы maker'ом: каждая структура Go и каждое её поле прочитаны в дерево
// и есть в TS.
func TestSelfSourcesComplete(t *testing.T) {
	svc := services(newSelfAPI(t))[0]

	for key, section := range map[string]string{"requests": "request", "responses": "response"} {
		for _, f := range list(svc[key]) {
			read := map[string][]string{}
			for _, d := range list(f["dtos"]) {
				name := strcase.ToPascal(d["name"].(string))
				read[name] = nil
				for _, field := range list(d["fields"]) {
					assert.Empty(t, field["errors"], "%s.%s.%s", section, name, field["name"])
					read[name] = append(read[name], strcase.ToPascal(field["name"].(string)))
				}
			}
			file := strcase.ToCamel(f["name"].(string))
			assert.Equal(t, goStructFields(t, filepath.Join("..", section, file+".go")), read, file)
			ts := tsKeys(t, filepath.Join("../../../frontend/src/api", section, file+".ts"))
			assert.Equal(t, ts["type"], read, "%s: типы TS", file)
			if section == "request" {
				assert.Equal(t, ts["const"], read, "%s: источники TS", file)
			}
		}
	}

	for _, c := range list(svc["controllers"]) {
		name := c["name"].(string)
		var endpoints []string
		for _, e := range list(c["endpoints"]) {
			endpoints = append(endpoints, strcase.ToPascal(e["name"].(string)))
		}
		ts := tsKeys(t, filepath.Join("../../../frontend/src/api/controller", strcase.ToKebab(name)+".ts"))
		assert.ElementsMatch(t, endpoints, ts["const"][strcase.ToCamel(name)], "%s: ключи TS", name)
	}
}

var (
	tsBlock = regexp.MustCompile(`(?s)export (type|const) (\w+)[^=]*= \{\n(.*?)\n?\}\n`)
	tsKey   = regexp.MustCompile(`(?m)^  (\w+)\??: `)
)

// tsKeys — ключи типов и объектов TS-файла в PascalCase: вид (type или const) → имя → ключи.
func tsKeys(t *testing.T, path string) map[string]map[string][]string {
	t.Helper()
	out := map[string]map[string][]string{"type": {}, "const": {}}
	for _, block := range tsBlock.FindAllStringSubmatch(readFile(t, path), -1) {
		var keys []string
		for _, key := range tsKey.FindAllStringSubmatch(block[3], -1) {
			keys = append(keys, strcase.ToPascal(strcase.ToSnake(key[1])))
		}
		out[block[1]][block[2]] = keys
	}
	return out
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
