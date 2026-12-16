package controller_test

import (
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

// Раздел API через HTTP: контроллеры, файлы, Dto, поля и endpoint (№2, №20–27).

// newMakerAPI — API над временной папкой с сервисами по шаблону maker.
func newMakerAPI(t *testing.T, dir string) *api {
	return newTemplateAPI(t, "maker", models.TemplateSet{SrcDir: dir}, dir)
}

func newNode(a *api, path string, body map[string]any) string {
	a.t.Helper()
	id := uuid.New().String()
	body["id"] = id
	require.Empty(a.t, a.ok("POST", path, body)["errors"], "%s %v", path, body)
	return id
}

func newFile(a *api, serviceId, section, name string) string {
	a.t.Helper()
	return newNode(a, "/api/dto-file/service/"+serviceId, map[string]any{"section": section, "name": name})
}

func newDto(a *api, fileId, name string) string {
	a.t.Helper()
	return newNode(a, "/api/dto/file/"+fileId, map[string]any{"name": name})
}

func newField(a *api, dtoId string, body map[string]any) string {
	a.t.Helper()
	return newNode(a, "/api/field/dto/"+dtoId, body)
}

// apiFile — файл раздела requests или responses первого сервиса.
func apiFile(a *api, section, name string) map[string]any {
	a.t.Helper()
	return byName(a.t, list(services(a)[0][section]), "name", name)
}

func dtoNode(a *api, section, file, name string) map[string]any {
	a.t.Helper()
	return byName(a.t, list(apiFile(a, section, file)["dtos"]), "name", name)
}

// putLinked — PUT со связанными: без выбора приходит список, затем повтор с выбором actions (текст
// строки → действие, остальные — по умолчанию; пусто — строка скрыта: её причина не выбрана).
func putLinked(a *api, path string, body map[string]any, actions map[string]string) (int, map[string]any) {
	a.t.Helper()
	first := a.ok("PUT", path, body)
	linked, ok := first["linked"].(map[string]any)
	require.True(a.t, ok, "linked в ответе: %v", first)
	choices := []map[string]any{}
	for _, l := range list(linked["links"]) {
		action, ok := actions[l["text"].(string)]
		if !ok {
			action = l["default"].(string)
		}
		if action == "" {
			continue
		}
		choices = append(choices, map[string]any{"id": l["id"], "action": action})
	}
	for text := range actions {
		require.Contains(a.t, linkedRows(a.t, first), text)
	}
	body["version"], body["choices"] = linked["version"], choices
	return a.do("PUT", path, body)
}

// snapshot — содержимое всех файлов папки.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out[path] = readFile(t, path)
		}
		return err
	}))
	return out
}

// withoutIds — узел дерева без id, которые меняет перечитывание; ссылка на Dto — его имя.
func withoutIds(v any, dtos map[any]any) any {
	switch v := v.(type) {
	case []any:
		out := []any{}
		for _, item := range v {
			out = append(out, withoutIds(item, dtos))
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, value := range v {
			switch key {
			case "id":
			case "dto_id", "request_id", "response_id":
				out[key] = dtos[value]
			default:
				out[key] = withoutIds(value, dtos)
			}
		}
		return out
	}
	return v
}

func stableTree(service map[string]any) any {
	dtos := map[any]any{}
	for _, section := range []string{"requests", "responses"} {
		for _, f := range list(service[section]) {
			for _, d := range list(f["dtos"]) {
				dtos[d["id"]] = section + "." + d["name"].(string)
			}
		}
	}
	return withoutIds(service, dtos)
}

// userAPI — сервис shop шаблона go: контроллер user; endpoint get — Request из двух файлов (object
// между ними) без Response, endpoint list — Response без Request.
func userAPI(t *testing.T, dir string) (a *api, sid, ctlId string) {
	a = newAPI(t, dir)
	sid = newNode(a, "/api/service", map[string]any{"name": "shop", "template": "go"})
	ctlId = newNode(a, "/api/controller/service/"+sid, map[string]any{"name": "user"})

	filter := newDto(a, newFile(a, sid, "request", "common"), "filter")
	newField(a, filter, map[string]any{"name": "title", "type": "string", "from_body": true})
	get := newDto(a, apiFile(a, "requests", "user")["id"].(string), "user_get")
	newField(a, get, map[string]any{"name": "id", "type": "int", "from_path": true})
	newField(a, get, map[string]any{"name": "user_token", "type": "string", "from_header": true, "from_query": true, "header": "X-Token"})
	newField(a, get, map[string]any{"name": "filters", "type": "object", "dto_id": filter, "array": true, "from_body": true})
	view := newDto(a, apiFile(a, "responses", "user")["id"].(string), "user_list")
	newField(a, view, map[string]any{"name": "created_at", "type": "datetime", "optional": true})

	newNode(a, "/api/endpoint/controller/"+ctlId, map[string]any{"name": "get", "method": "POST", "path": "/:id", "request_id": get})
	newNode(a, "/api/endpoint/controller/"+ctlId, map[string]any{"name": "list", "method": "GET", "path": "/", "response_id": view})

	return a, sid, ctlId
}

// Сгенерированный сервис собирается, его обработчик читает path и header и отвечает 204; после
// перечитывания дерево то же.
func TestApiSection(t *testing.T) {
	dir := t.TempDir()
	a, _, _ := userAPI(t, dir)

	svc := services(a)[0]
	assert.Equal(t, true, svc["has_api"])
	assert.Equal(t, []any{"common", "user"}, names(list(svc["requests"]), "name"))
	assert.Equal(t, []any{"user"}, names(list(svc["responses"]), "name"))
	filter, get, view := dtoNode(a, "requests", "common", "filter"), dtoNode(a, "requests", "user", "user_get"), dtoNode(a, "responses", "user", "user_list")
	fields := list(get["fields"])
	require.Len(t, fields, 3)
	assert.Equal(t, map[string]any{
		"id": fields[1]["id"], "name": "user_token", "saved_name": "user_token", "type": "string", "dto_id": nil,
		"array": false, "optional": false, "from_path": false, "from_header": true, "from_body": false, "from_query": true,
		"header": "X-Token", "draft": false, "errors": []any{}, "source_id": nil,
	}, fields[1])
	assert.Equal(t, "object", fields[2]["type"])
	assert.Equal(t, filter["id"], fields[2]["dto_id"])
	assert.Equal(t, true, fields[0]["from_path"])
	assert.Equal(t, true, fields[2]["from_body"])
	endpoints := list(list(svc["controllers"])[0]["endpoints"])
	require.Len(t, endpoints, 2)
	assert.Equal(t, []any{get["id"], nil}, []any{endpoints[0]["request_id"], endpoints[0]["response_id"]})
	assert.Equal(t, []any{nil, view["id"]}, []any{endpoints[1]["request_id"], endpoints[1]["response_id"]})

	before := stableTree(svc)
	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, before, stableTree(services(a)[0]))
	assert.Equal(t, before, stableTree(services(newAPI(t, dir))[0]))

	if testing.Short() {
		t.Skip("собирает и запускает сгенерированный сервис")
	}
	shop := filepath.Join(dir, "shop")
	goServiceBuild(t, shop)
	runGenerated(t, shop)
}

// runGenerated запускает обработчик get сервиса shop через httptest, без базы.
func runGenerated(t *testing.T, shop string) {
	t.Helper()
	handler := filepath.Join(shop, "api/controller/user/get.go")
	src := readFile(t, handler)
	require.Contains(t, src, "\treturn nil, nil\n")
	src = strings.Replace(src, "\treturn nil, nil\n", `	if req.Id != 7 || req.UserToken != "secret" || len(req.Filters) != 1 || req.Filters[0].Title != "a" {
		panic(req)
	}
	return nil, nil
`, 1)
	require.NoError(t, os.WriteFile(handler, []byte(src), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(shop, "api/controller/user/get_test.go"), []byte(`package user

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestGet(t *testing.T) {
	server := echo.New()
	New(server, nil, nil)
	req := httptest.NewRequest("POST", "/api/user/7?user_token=other", strings.NewReader(`+"`"+`{"id": 8, "filters": [{"title": "a"}]}`+"`"+`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Token", "secret")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
`), 0o644))
	cmd := exec.Command("go", "test", "./api/controller/user")
	cmd.Dir = shop
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go test:\n%s", out)
}

// Сервис старого формата (№47): раздела API нет, операции — 400 с причиной, папка не меняется;
// таблицы работают.
func TestServiceOfOldFormat(t *testing.T) {
	dir := t.TempDir()
	a, _, _ := userAPI(t, dir)
	shop := filepath.Join(dir, "shop")
	require.NoError(t, os.Rename(filepath.Join(shop, "api/controller"), filepath.Join(shop, "controller")))
	require.NoError(t, os.RemoveAll(filepath.Join(shop, "api")))
	a.ok("POST", "/api/service/reload", nil)

	svc := services(a)[0]
	assert.Equal(t, false, svc["has_api"])
	for _, key := range []string{"controllers", "requests", "responses"} {
		assert.Equal(t, []any{}, svc[key], key)
	}
	before, sid := snapshot(t, shop), svc["id"].(string)
	for path, body := range map[string]map[string]any{
		"/api/controller/service/": {"name": "order"},
		"/api/dto-file/service/":   {"section": "request", "name": "order"},
	} {
		for _, draft := range []bool{false, true} {
			body["id"], body["draft"] = uuid.New().String(), draft
			code, out := a.do("POST", path+sid, body)
			assert.Equal(t, http.StatusBadRequest, code, path)
			assert.Contains(t, out["message"], "no API section", path)
		}
	}
	assert.Equal(t, before, snapshot(t, shop))
	assert.Equal(t, stableTree(svc), stableTree(services(a)[0]), "черновиков не осталось")

	newNode(a, "/api/entity/service/"+sid, map[string]any{"name": "product"})
	assert.FileExists(t, filepath.Join(shop, "entity/product.go"))
}

// Dto и поле дописываются в Go- и TS-файлы раздела; изменение и удаление доходят до обоих.
func TestDtoAndFieldChanges(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)
	sid := newNode(a, "/api/service", map[string]any{"name": "shop", "template": "maker"})
	fileId := newFile(a, sid, "request", "userProfile")
	tag, create := newDto(a, fileId, "tag"), newDto(a, fileId, "create")
	goFile := func() string {
		return strings.Join(strings.Fields(readFile(t, filepath.Join(dir, "shop/backend/api/request/userProfile.go"))), " ")
	}
	tsFile := func() string { return readFile(t, filepath.Join(dir, "shop/frontend/src/api/request/userProfile.ts")) }

	fieldId := uuid.New().String()
	out := a.ok("POST", "/api/field/dto/"+create, map[string]any{"draft": true, "id": fieldId, "name": "tags", "type": "object", "from_body": true})
	assert.Equal(t, []string{"dto_id: required"}, errorsOf(out))
	assert.NotContains(t, goFile(), "Tags")
	body := map[string]any{"name": "tags", "type": "object", "dto_id": tag, "array": true, "from_body": true}
	assert.Empty(t, errorsOf(a.ok("PUT", "/api/field/"+fieldId, body)))
	assert.Contains(t, goFile(), "Tags []Tag `json:\"tags\"`")
	assert.Contains(t, tsFile(), "export type Create = {\n  tags: request.Tag[]\n}")

	assert.Empty(t, errorsOf(a.ok("PUT", "/api/dto/"+tag, map[string]any{"name": "label"})))
	assert.Contains(t, goFile(), "Tags []Label `json:\"tags\"`")
	assert.Empty(t, errorsOf(a.ok("PUT", "/api/field/"+fieldId, map[string]any{"name": "tags", "type": "int", "from_query": true})))
	assert.Contains(t, goFile(), "Tags int `query:\"tags\" json:\"-\"`")
	assert.Contains(t, tsFile(), "tags: 'query'")

	// в Response источников нет
	view := newDto(a, newFile(a, sid, "response", "view"), "view")
	code, out := a.do("POST", "/api/field/dto/"+view, map[string]any{"id": uuid.New().String(), "name": "total", "type": "int", "from_body": true})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{"sources: only for fields of request"}, errorsOf(out))

	a.ok("DELETE", "/api/field/"+fieldId, nil)
	assert.NotContains(t, goFile(), "Tags")
	code, _ = a.do("PUT", "/api/field/"+fieldId, map[string]any{"name": "tags", "type": "int"})
	assert.Equal(t, http.StatusNotFound, code)
}

// Удаление Dto (№19.4, №20): поле другого Dto — строка, endpoint — предупреждение с причинами; после
// выбора endpoint остаётся с пустым Request.
func TestDtoDeleteWithLinks(t *testing.T) {
	dir := t.TempDir()
	a, _, _ := userAPI(t, dir)
	newNode(a, "/api/endpoint/controller/"+list(services(a)[0]["controllers"])[0]["id"].(string), map[string]any{
		"name": "find", "method": "POST", "path": "/find", "request_id": dtoNode(a, "requests", "common", "filter")["id"],
	})
	filter := dtoNode(a, "requests", "common", "filter")["id"].(string)
	before := snapshot(t, dir)

	for _, body := range []map[string]any{{"preview": true}, nil, {"version": "stale"}} {
		out := a.ok("DELETE", "/api/dto/"+filter, body)
		rows := linkedRows(t, out)
		require.Len(t, rows, 1)
		row := rows["request / user_get / filters"]
		assert.Equal(t, []any{"unlink", "delete"}, row["actions"])
		assert.Equal(t, "unlink", row["default"])
		assert.Equal(t, "field", row["kind"])
		assert.Equal(t, []any{filter}, row["causes"])
		linked := out["linked"].(map[string]any)
		assert.Equal(t, []any{map[string]any{
			"id": endpointNamed(a, "find"), "kind": "endpoint", "service": "shop", "text": "user / find", "causes": []any{filter},
		}}, linked["endpoints"])
		assert.Equal(t, []any{}, linked["manual"])
	}
	assert.Equal(t, before, snapshot(t, dir))

	code, out := deleteLinked(a, "/api/dto/"+filter, map[string]string{"request / user_get / filters": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.Equal(t, []any{"id", "user_token"}, names(list(dtoNode(a, "requests", "user", "user_get")["fields"]), "name"))
	endpoint := byName(t, list(list(services(a)[0]["controllers"])[0]["endpoints"]), "name", "find")
	assert.Nil(t, endpoint["request_id"])
	assert.Empty(t, endpoint["errors"])
}

// Переименование контроллера, endpoint, файла и Dto (№27, №29, №45) — через список с выбором.
func TestRenameWithLinks(t *testing.T) {
	dir := t.TempDir()
	a, _, ctlId := userAPI(t, dir)
	api := filepath.Join(dir, "shop/api")

	code, out := putLinked(a, "/api/controller/"+ctlId, map[string]any{"name": "account"}, map[string]string{"response / user": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.Equal(t, "account", controllerNode(a, ctlId)["name"])
	assert.FileExists(t, filepath.Join(api, "request/account.go"))
	assert.FileExists(t, filepath.Join(api, "response/user.go"))
	dtoNode(a, "requests", "account", "account_get")

	get := byName(t, list(controllerNode(a, ctlId)["endpoints"]), "name", "get")
	body := map[string]any{"name": "fetch", "method": "POST", "path": "/:id", "request_id": get["request_id"]}
	code, out = putLinked(a, "/api/endpoint/"+get["id"].(string), body, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, get["request_id"], dtoNode(a, "requests", "account", "account_fetch")["id"])

	fileId := apiFile(a, "requests", "account")["id"].(string)
	code, out = putLinked(a, "/api/dto-file/"+fileId, map[string]any{"name": "profile"}, map[string]string{
		"account": "keep", "request / account_fetch": "", "response / account_list": "",
	})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.FileExists(t, filepath.Join(api, "request/profile.go"))

	// рукописный обработчик: строк нет, предупреждение есть
	handler := filepath.Join(api, "controller/account/fetch.go")
	require.NoError(t, os.WriteFile(handler, []byte(strings.Replace(readFile(t, handler), "return nil, nil", "return nil, nil // done", 1)), 0o644))
	a.ok("POST", "/api/service/reload", nil)
	dtoId := dtoNode(a, "requests", "profile", "account_fetch")["id"].(string)
	linked := a.ok("PUT", "/api/dto/"+dtoId, map[string]any{"name": "fetch"})["linked"].(map[string]any)
	assert.Equal(t, []any{}, linked["links"])
	assert.Equal(t, []any{map[string]any{
		"id": endpointNamed(a, "fetch"), "kind": "endpoint", "service": "shop", "text": "account / fetch", "causes": []any{dtoId},
	}}, linked["manual"])
	code, out = putLinked(a, "/api/dto/"+dtoId, map[string]any{"name": "fetch"}, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Contains(t, readFile(t, handler), "req request.Fetch)")
}

// Перенос Dto в другой файл (№30): file_id; без него файл прежний.
func TestDtoMovesBetweenFiles(t *testing.T) {
	a, _, _ := userAPI(t, t.TempDir())
	filter := dtoNode(a, "requests", "common", "filter")["id"].(string)

	assert.Empty(t, a.ok("PUT", "/api/dto/"+filter, map[string]any{"name": "filter", "file_id": apiFile(a, "requests", "user")["id"]})["errors"])
	assert.Equal(t, filter, dtoNode(a, "requests", "user", "filter")["id"])
	assert.Empty(t, a.ok("PUT", "/api/dto/"+filter, map[string]any{"name": "search"})["errors"])
	assert.Equal(t, filter, dtoNode(a, "requests", "user", "search")["id"])

	code, out := a.do("PUT", "/api/dto/"+filter, map[string]any{"name": "search", "file_id": apiFile(a, "responses", "user")["id"]})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{"file_id: file is not found in request"}, errorsOf(out))
}

// Удаление контроллера с группами (№26) и файла: нужная чужому endpoint группа по умолчанию остаётся,
// в строке видно, кому.
func TestDeleteControllerAndFile(t *testing.T) {
	dir := t.TempDir()
	a, sid, ctlId := userAPI(t, dir)
	order := newNode(a, "/api/controller/service/"+sid, map[string]any{"name": "order"})
	newNode(a, "/api/endpoint/controller/"+order, map[string]any{
		"name": "get", "method": "GET", "path": "/", "response_id": dtoNode(a, "responses", "user", "user_list")["id"],
	})

	rows := linkedRows(t, a.ok("DELETE", "/api/controller/"+ctlId, map[string]any{"preview": true}))
	assert.Equal(t, "delete", rows["request / user"]["default"])
	assert.Equal(t, []any{}, rows["request / user"]["used_by"])
	assert.Equal(t, "keep", rows["response / user"]["default"])
	assert.Equal(t, []any{"order / get"}, rows["response / user"]["used_by"])
	code, out := deleteLinked(a, "/api/controller/"+ctlId, map[string]string{"request / user": "delete", "response / user": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.Equal(t, []any{"order"}, names(controllersOf(a, sid), "name"))
	assert.Equal(t, []any{"common", "order"}, names(list(services(a)[0]["requests"]), "name"))
	assert.NoFileExists(t, filepath.Join(dir, "shop/api/request/user_factory.go"))

	fileId := apiFile(a, "responses", "user")["id"].(string)
	linked := a.ok("DELETE", "/api/dto-file/"+fileId, map[string]any{"preview": true})["linked"].(map[string]any)
	assert.Equal(t, []any{"order / get"}, names(list(linked["endpoints"]), "text"))
	code, out = deleteLinked(a, "/api/dto-file/"+fileId, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, []any{"order"}, names(list(services(a)[0]["responses"]), "name"))
}

// Dto из select у endpoint (№23, №25): имя по умолчанию, существующий или новый файл, выбор — одной
// операцией; ошибка не оставляет ничего.
func TestDtoForEndpoint(t *testing.T) {
	a, _, _ := userAPI(t, t.TempDir())
	endpoint := endpointNamed(a, "list")
	defaultName := func(section string) any {
		return a.ok("POST", "/api/dto/name", map[string]any{"endpoint_id": endpoint, "section": section})["name"]
	}
	assert.Equal(t, "user_list", defaultName("request"))
	assert.Equal(t, "user_list2", defaultName("response"))
	code, out := a.do("POST", "/api/dto/name", map[string]any{"endpoint_id": endpoint, "section": "other"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{"section: 'other' must be request or response"}, errorsOf(out))

	before := services(a)
	code, out = a.do("POST", "/api/dto/endpoint/"+endpoint, map[string]any{
		"id": uuid.New().String(), "section": "request", "name": "filter", "file_id": uuid.New().String(), "file_name": "common",
	})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{
		"name: Dto 'filter' already exists in request", "file_name: file 'common' already exists in request",
	}, errorsOf(out))
	assert.Equal(t, before, services(a))

	chosen := func() map[string]any {
		return byName(t, list(list(services(a)[0]["controllers"])[0]["endpoints"]), "name", "list")
	}
	dtoId, fileId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/dto/endpoint/"+endpoint, map[string]any{
		"id": dtoId, "section": "request", "name": "user_list", "file_id": fileId, "file_name": "search",
	})
	assert.Equal(t, fileId, apiFile(a, "requests", "search")["id"])
	assert.Equal(t, dtoId, dtoNode(a, "requests", "search", "user_list")["id"])
	assert.Equal(t, dtoId, chosen()["request_id"])

	second := uuid.New().String()
	a.ok("POST", "/api/dto/endpoint/"+endpoint, map[string]any{
		"id": second, "section": "response", "name": "user_list2", "file_id": apiFile(a, "responses", "user")["id"],
	})
	assert.Equal(t, second, chosen()["response_id"])
	assert.Equal(t, dtoId, chosen()["request_id"])
}

// Поле сохраняет все признаки и источники и при создании, и при изменении.
func TestFieldFlags(t *testing.T) {
	a, _, _ := userAPI(t, t.TempDir())
	dtoId := dtoNode(a, "requests", "common", "filter")["id"].(string)
	flags := []string{"array", "optional", "from_path", "from_header", "from_body", "from_query"}
	fieldId := uuid.New().String()
	check := func(method, path string) {
		t.Helper()
		for _, on := range flags {
			body := map[string]any{"id": fieldId, "name": "code", "type": "int"}
			for _, flag := range flags {
				body[flag] = flag == on
			}
			assert.Empty(t, a.ok(method, path, body)["errors"])
			field := byName(t, list(dtoNode(a, "requests", "common", "filter")["fields"]), "name", "code")
			for _, flag := range flags {
				assert.Equal(t, flag == on, field[flag], "%s: %s при %s", method, flag, on)
			}
			if method == "POST" {
				a.ok("DELETE", "/api/field/"+fieldId, nil)
			}
		}
	}
	check("POST", "/api/field/dto/"+dtoId)
	newNode(a, "/api/field/dto/"+dtoId, map[string]any{"name": "other", "type": "int"})
	a.ok("POST", "/api/field/dto/"+dtoId, map[string]any{"id": fieldId, "name": "code", "type": "int"})
	check("PUT", "/api/field/"+fieldId)
}

// Preview только показывает список, даже с верным выбором.
func TestDeletePreviewChangesNothing(t *testing.T) {
	dir := t.TempDir()
	a, _, ctlId := userAPI(t, dir)
	before := snapshot(t, dir)
	for _, path := range []string{
		"/api/controller/" + ctlId, "/api/dto/" + dtoNode(a, "requests", "common", "filter")["id"].(string),
		"/api/dto-file/" + apiFile(a, "requests", "common")["id"].(string),
	} {
		linked := a.ok("DELETE", path, map[string]any{"preview": true})["linked"].(map[string]any)
		choices := []map[string]any{}
		for _, l := range list(linked["links"]) {
			choices = append(choices, map[string]any{"id": l["id"], "action": l["default"]})
		}
		out := a.ok("DELETE", path, map[string]any{"preview": true, "version": linked["version"], "choices": choices})
		assert.Equal(t, linked, out["linked"], path)
	}
	assert.Equal(t, before, snapshot(t, dir))
}

// Имя по умолчанию берётся из черновиков, имена черновиков Dto заняты.
func TestDtoNameOfDrafts(t *testing.T) {
	a, sid, _ := userAPI(t, t.TempDir())
	ctlId, epId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"draft": true, "id": ctlId, "name": "", "path": "bad"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": ""})
	name := func() any {
		return a.ok("POST", "/api/dto/name", map[string]any{"endpoint_id": epId, "section": "request"})["name"]
	}
	a.ok("POST", "/api/dto/file/"+apiFile(a, "requests", "user")["id"].(string), map[string]any{"draft": true, "id": uuid.New().String(), "name": ""})
	assert.Equal(t, "", name(), "имён нет — предложить нечего")
	a.ok("PUT", "/api/controller/"+ctlId, map[string]any{"name": "order", "path": "bad"})
	assert.Equal(t, "order", name())
	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "create"})
	assert.Equal(t, "order_create", name())
	a.ok("POST", "/api/dto/file/"+apiFile(a, "requests", "order")["id"].(string), map[string]any{"draft": true, "id": uuid.New().String(), "name": "order_create"})
	assert.Equal(t, "order_create2", name())

	// записанный endpoint с новым именем в черновике
	a.ok("PUT", "/api/endpoint/"+endpointNamed(a, "list"), map[string]any{"name": "all", "method": "bad", "path": "/"})
	out := a.ok("POST", "/api/dto/name", map[string]any{"endpoint_id": endpointNamed(a, "all"), "section": "request"})
	assert.Equal(t, "user_all", out["name"])
}
