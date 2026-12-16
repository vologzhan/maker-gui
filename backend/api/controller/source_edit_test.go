package controller_test

import (
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Правка источника меняет клиентов других сервисов через окно (№7, №8, №24, №33, №36).

// clientOfUser — два сервиса; клиент order-service выбрал endpoint items у user-service.
func clientOfUser(t *testing.T, items ...string) (*api, string) {
	t.Helper()
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	mustCreateClient(a, owner)
	mustChoose(a, items...)
	return a, dir
}

func clientCode(t *testing.T, dir, file string) string {
	t.Helper()
	return readFile(t, filepath.Join(dir, "order-service/client/user-service", file+".go"))
}

func sourceDto(a *api, section, name string) map[string]any {
	a.t.Helper()
	file := byName(a.t, list(service(a, "user-service")[section]), "name", "user")
	return byName(a.t, list(file["dtos"]), "name", name)
}

func sourceField(a *api, section, dto, name string) map[string]any {
	a.t.Helper()
	return byName(a.t, list(sourceDto(a, section, dto)["fields"]), "name", name)
}

func sourceEndpoint(a *api, name string) map[string]any {
	a.t.Helper()
	ctl := byName(a.t, list(service(a, "user-service")["controllers"]), "name", "user")
	return byName(a.t, list(ctl["endpoints"]), "name", name)
}

func sourceController(a *api) string {
	a.t.Helper()
	return byName(a.t, list(service(a, "user-service")["controllers"]), "name", "user")["id"].(string)
}

// changed — тело PUT: прежние значения узла с правкой change.
func changed(node, change map[string]any) map[string]any {
	body := map[string]any{}
	for _, key := range []string{
		"name", "method", "path", "request_id", "response_id",
		"type", "array", "optional", "header", "from_path", "from_header", "from_body", "from_query", "dto_id",
	} {
		if v, ok := node[key]; ok {
			body[key] = v
		}
	}
	for key, v := range change {
		body[key] = v
	}
	return body
}

// external — предупреждения о других сервисах: «сервис: текст».
func external(out map[string]any) []string {
	texts := []string{}
	linked, _ := out["linked"].(map[string]any)
	for _, n := range list(linked["external"]) {
		texts = append(texts, n["service"].(string)+": "+n["text"].(string))
	}
	return texts
}

// clientRows — строки других сервисов: текст → «новое имя: действия».
func clientRows(a *api, out map[string]any) map[string]string {
	a.t.Helper()
	rows := map[string]string{}
	for text, l := range linkedRows(a.t, out) {
		if l["service"] != "order-service" {
			continue
		}
		actions := []string{}
		for _, action := range l["actions"].([]any) {
			actions = append(actions, action.(string))
		}
		rows[text] = l["new_name"].(string) + ": " + strings.Join(actions, "/")
	}
	return rows
}

// mustEdit — PUT с выбором actions записан, и клиент после него не расходится с источником.
func mustEdit(a *api, path string, body map[string]any, actions map[string]string) {
	a.t.Helper()
	code, out := putLinked(a, path, body, actions)
	require.Equal(a.t, http.StatusOK, code, "%v", out)
	require.Empty(a.t, out["errors"])
	require.Nil(a.t, out["linked"])
	require.Empty(a.t, staleOf(a))
	reload(a)
	require.Empty(a.t, staleOf(a))
}

func sorted(names []string) []string {
	slices.Sort(names)
	return names
}

func buildBoth(t *testing.T, dir string) {
	t.Helper()
	if testing.Short() {
		return
	}
	for _, name := range []string{"user-service", "order-service"} {
		goServiceBuild(t, filepath.Join(dir, name))
	}
}

// Путь endpoint: без выбора — список с предупреждением, файлы не тронуты; с выбором записаны оба сервиса.
func TestEndpointEditFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	get := sourceEndpoint(a, "get")
	path, body := "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"path": "/one/:id"})
	written := snapshot(t, dir)

	out := a.ok("PUT", path, body)
	assert.Equal(t, []string{"order-service: user-service / user_get: changed"}, external(out))
	assert.Empty(t, linkedRows(t, out))
	assert.Equal(t, written, snapshot(t, dir))

	mustEdit(a, path, body, nil)
	assert.Contains(t, clientCode(t, dir, "client"), `"/api/user/one/:id"`)
	assert.Contains(t, readFile(t, filepath.Join(dir, "user-service/api/controller/user/di.go")), `"/one/:id"`)
	buildBoth(t, dir)
}

// Переименование endpoint: Rename и Keep имени метода; Dto с автоименем и его Dto в клиенте — цепочка строк.
func TestEndpointRenameFollowedByClient(t *testing.T) {
	for name, c := range map[string]struct {
		actions map[string]string
		method  string
		dto     string
		ref     string
	}{
		"rename": {map[string]string{"request / user_get": "rename"}, "UserFind(ctx context.Context, req UserFindRequest)", "type UserFindRequest", "UserFind"},
		"keep names": {map[string]string{
			"user-service / user_get": "keep", "user-service / request / user_get": "keep",
		}, "UserGet(ctx context.Context, req UserGetRequest)", "type UserGetRequest", "UserFind"},
		"keep source dto": {map[string]string{
			"request / user_get": "keep", "user-service / request / user_get": "",
		}, "UserFind(ctx context.Context, req UserGetRequest)", "type UserGetRequest", "UserGet"},
	} {
		t.Run(name, func(t *testing.T) {
			a, dir := clientOfUser(t, "+user/get")
			get := sourceEndpoint(a, "get")
			path, body := "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"name": "find"})

			out := a.ok("PUT", path, body)
			assert.Equal(t, map[string]string{
				"user-service / user_get":           "user_find: rename/keep",
				"user-service / request / user_get": "user_find: rename/keep",
			}, clientRows(a, out))
			rows := linkedRows(t, out)
			assert.Equal(t, []any{get["id"]}, rows["user-service / user_get"]["causes"])
			assert.Equal(t, []any{rows["request / user_get"]["id"]}, rows["user-service / request / user_get"]["causes"])
			assert.Empty(t, external(out))

			mustEdit(a, path, body, c.actions)
			assert.Contains(t, clientCode(t, dir, "client"), "// maker:endpoint=user/find\n")
			assert.Contains(t, clientCode(t, dir, "client"), c.method)
			assert.Contains(t, clientCode(t, dir, "request"), "// maker:dto="+c.ref+"\n"+c.dto)
			buildBoth(t, dir)
		})
	}
}

// Переименование контроллера и файла Dto: имя метода зависит от корня или от строки контроллера.
func TestControllerRenameFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	ctl := sourceController(a)
	path, body := "/api/controller/"+ctl, map[string]any{"name": "person", "path": "/api/person"}
	out := a.ok("PUT", path, body)
	rows := linkedRows(t, out)
	assert.Equal(t, "person_get: rename/keep", clientRows(a, out)["user-service / user_get"])
	assert.Equal(t, []any{ctl}, rows["user-service / user_get"]["causes"])
	assert.Equal(t, []any{rows["request / user_get"]["id"]}, rows["user-service / request / user_get"]["causes"])
	assert.Equal(t, []string{"order-service: user-service / user_get: changed"}, external(out))
	mustEdit(a, path, body, map[string]string{"user-service / request / user_get": "keep"})
	assert.Contains(t, clientCode(t, dir, "client"), "PersonGet(ctx context.Context, req UserGetRequest)")
	assert.Contains(t, clientCode(t, dir, "client"), `"/api/person/:id"`)

	// файл второго раздела и контроллер — строки; метод клиента ждёт строку контроллера
	file := byName(t, list(service(a, "user-service")["requests"]), "name", "person")["id"].(string)
	path, body = "/api/dto-file/"+file, map[string]any{"name": "human"}
	out = a.ok("PUT", path, body)
	rows = linkedRows(t, out)
	assert.Equal(t, []any{rows["person"]["id"]}, rows["user-service / person_get"]["causes"])
	mustEdit(a, path, body, nil)
	before := clientCode(t, dir, "client")
	assert.Contains(t, before, "HumanGet(")
	file = byName(t, list(service(a, "user-service")["responses"]), "name", "human")["id"].(string)
	mustEdit(a, "/api/dto-file/"+file, map[string]any{"name": "person"}, map[string]string{
		"human": "keep", "user-service / human_get": "", "request / human_get": "", "request / human_create": "",
	})
	assert.Equal(t, before, clientCode(t, dir, "client"))
	buildBoth(t, dir)
}

// Имя, заданное человеком или оставленное раньше, не спрашивают; занятое новое имя — только Keep.
func TestClientNamesFollowOnlyAutomatic(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get", "+user/create")
	profile := sourceDto(a, "responses", "profile")["id"].(string)
	body := map[string]any{"name": "bio"}
	mustEdit(a, "/api/dto/"+profile, body, map[string]string{"user-service / response / profile": "keep"})
	assert.Contains(t, clientCode(t, dir, "response"), "// maker:dto=Bio\ntype ProfileResponse struct")

	bio := sourceDto(a, "responses", "bio")["id"].(string)
	out := a.ok("PUT", "/api/dto/"+bio, map[string]any{"name": "about"})
	assert.Empty(t, linkedRows(t, out))
	assert.Equal(t, []string{"order-service: user-service / response / profile: changed"}, external(out))
	mustEdit(a, "/api/dto/"+bio, map[string]any{"name": "about"}, nil)

	out = a.ok("PUT", "/api/dto/"+sourceDto(a, "responses", "user")["id"].(string), map[string]any{"name": "profile"})
	assert.Equal(t, map[string]string{"user-service / response / user": "profile: keep"}, clientRows(a, out))
	mustEdit(a, "/api/dto/"+sourceDto(a, "responses", "user")["id"].(string), map[string]any{"name": "profile"}, nil)
	assert.Contains(t, clientCode(t, dir, "response"), "// maker:dto=Profile\ntype UserResponse struct")
	buildBoth(t, dir)
}

// Поле: ключ JSON меняется всегда, имя Go — Rename или Keep; тип и источники — предупреждение. Поля, которого
// в клиенте нет, правка и добавление поля — без окна.
func TestFieldEditFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get", "-responses/user/id")
	field := sourceField(a, "responses", "user", "name")
	path := "/api/field/" + field["id"].(string)
	body := changed(field, map[string]any{"name": "title"})
	written := snapshot(t, dir)
	out := a.ok("PUT", path, body)
	assert.Equal(t, map[string]string{"user-service / response / user / name": "title: rename/keep"}, clientRows(a, out))
	assert.Empty(t, external(out))
	assert.Equal(t, written, snapshot(t, dir))
	mustEdit(a, path, body, map[string]string{"user-service / response / user / name": "keep"})
	assert.Regexp(t, "Name +string +`json:\"title\"` // maker:field=title", clientCode(t, dir, "response"))

	// имя в клиенте оставлено: дальше — только предупреждение
	body = changed(sourceField(a, "responses", "user", "title"), map[string]any{"name": "label", "type": "int"})
	path = "/api/field/" + sourceField(a, "responses", "user", "title")["id"].(string)
	out = a.ok("PUT", path, body)
	assert.Empty(t, linkedRows(t, out))
	assert.Equal(t, []string{"order-service: user-service / response / user / name: changed"}, external(out))
	mustEdit(a, path, body, nil)
	assert.Regexp(t, "Name +int +`json:\"label\"` // maker:field=label", clientCode(t, dir, "response"))

	verbose := sourceField(a, "requests", "user_get", "verbose")
	body = changed(verbose, map[string]any{"name": "all"})
	mustEdit(a, "/api/field/"+verbose["id"].(string), body, nil)
	assert.Regexp(t, "All +bool +`query:\"all\" json:\"-\"`\n", clientCode(t, dir, "request"))
	all := sourceField(a, "requests", "user_get", "all")
	body = changed(all, map[string]any{"from_query": false, "from_header": true})
	mustEdit(a, "/api/field/"+all["id"].(string), body, nil)
	assert.Contains(t, clientCode(t, dir, "request"), `header:"All"`)
	buildBoth(t, dir)

	before := clientCode(t, dir, "response")
	id := sourceField(a, "responses", "user", "id")
	out = a.ok("PUT", "/api/field/"+id["id"].(string), changed(id, map[string]any{"name": "uid"}))
	assert.Nil(t, out["linked"])
	assert.Empty(t, out["errors"])
	newField(a, sourceDto(a, "responses", "user")["id"].(string), map[string]any{"name": "age", "type": "int"})
	assert.Equal(t, before, clientCode(t, dir, "response"))
	assert.Empty(t, staleOf(a))
	assert.Nil(t, a.ok("DELETE", "/api/field/"+sourceField(a, "responses", "user", "age")["id"].(string), nil)["linked"])
}

// Удаление endpoint: метод и его Dto уходят из клиента; без клиентов — без окна, как раньше.
func TestEndpointDeleteFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get", "+user/create")
	path := "/api/endpoint/" + sourceEndpoint(a, "get")["id"].(string)
	written := snapshot(t, dir)
	for _, body := range []map[string]any{{"preview": true}, {}, {"version": "old"}} {
		assert.Equal(t, []string{
			"order-service: user-service / user_get: deleted", "order-service: user-service / request / user_get: deleted",
		}, external(a.ok("DELETE", path, body)))
		assert.Equal(t, written, snapshot(t, dir))
	}
	code, out := deleteLinked(a, path, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.Nil(t, out["linked"])
	assert.NotContains(t, clientCode(t, dir, "client"), "UserGet")
	assert.NotContains(t, clientCode(t, dir, "request"), "UserGet")
	assert.NoFileExists(t, filepath.Join(dir, "user-service/api/controller/user/get.go"))
	assert.Empty(t, staleOf(a))
	buildBoth(t, dir)

	order := byName(t, list(service(a, "order-service")["controllers"]), "name", "order")["id"].(string)
	plain := newNode(a, "/api/endpoint/controller/"+order, map[string]any{"name": "list", "method": "GET", "path": ""})
	assert.Nil(t, a.ok("DELETE", "/api/endpoint/"+plain, nil)["linked"])
	assert.NoFileExists(t, filepath.Join(dir, "order-service/api/controller/order/list.go"))
	code, _ = a.do("DELETE", "/api/endpoint/"+plain, nil)
	assert.Equal(t, http.StatusNotFound, code)
}

// Удаление поля, Dto, файла и контроллера.
func TestDeleteFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get", "+user/create")
	field := "/api/field/" + sourceField(a, "responses", "user", "name")["id"].(string)
	assert.Equal(t, []string{"order-service: user-service / response / user / name: deleted"},
		external(a.ok("DELETE", field, map[string]any{"preview": true})))
	code, out := deleteLinked(a, field, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, []string{"id", "profile"}, clientFields(a, "responses/user"))

	// ссылка на Dto: Unlink — тип поля меняется, Delete — поля нет; окно говорит об обоих
	path := "/api/dto/" + sourceDto(a, "responses", "profile")["id"].(string)
	assert.Equal(t, []string{
		"order-service: user-service / response / profile: deleted",
		"order-service: user-service / response / user / profile: changed or deleted",
	}, external(a.ok("DELETE", path, map[string]any{"preview": true})))
	code, out = deleteLinked(a, path, map[string]string{"response / user / profile": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.Nil(t, out["linked"])
	assert.Regexp(t, "Profile +string ", clientCode(t, dir, "response"))
	assert.Empty(t, staleOf(a))
	buildBoth(t, dir)

	file := byName(t, list(service(a, "user-service")["responses"]), "name", "user")["id"].(string)
	out = a.ok("DELETE", "/api/dto-file/"+file, map[string]any{"preview": true})
	assert.Equal(t, []string{
		"order-service: user-service / user_get: changed", "order-service: user-service / user_create: changed",
		"order-service: user-service / response / user: deleted",
	}, external(out))
	code, out = deleteLinked(a, "/api/dto-file/"+file, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Empty(t, staleOf(a))
	buildBoth(t, dir)

	ctl := "/api/controller/" + sourceController(a)
	assert.Contains(t, external(a.ok("DELETE", ctl, map[string]any{"preview": true})), "order-service: user-service / user_get: deleted")
	code, out = deleteLinked(a, ctl, map[string]string{"request / user": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Empty(t, userServiceClient(a)["endpoints"])
	assert.Empty(t, staleOf(a))
	buildBoth(t, dir)
}

// Файл Dto удаляют вместе с контроллером: Dto другого контроллера в клиенте зависят от этой строки.
func TestControllerFileDeleteFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t)
	ctl := newNode(a, "/api/controller/service/"+service(a, "user-service")["id"].(string), map[string]any{"name": "admin"})
	newNode(a, "/api/endpoint/controller/"+ctl, map[string]any{"name": "one", "method": "GET", "path": "", "request_id": sourceDto(a, "requests", "user_create")["id"], "response_id": sourceDto(a, "responses", "user")["id"]})
	mustChoose(a, "+admin/one")
	path := "/api/controller/" + sourceController(a)
	linked := a.ok("DELETE", path, map[string]any{"preview": true})
	request, response := linkedRows(t, linked)["request / user"]["id"], linkedRows(t, linked)["response / user"]["id"]
	causes := map[any]any{}
	for _, n := range list(linked["linked"].(map[string]any)["external"]) {
		causes[n["text"]] = n["causes"]
	}
	assert.Equal(t, map[any]any{
		"user-service / admin_one: changed":             []any{request, response},
		"user-service / request / user_create: deleted": []any{request},
		"user-service / response / user: deleted":       []any{response},
		"user-service / response / profile: deleted":    []any{response},
	}, causes)
	assert.Len(t, external(linked), 4)
	code, out := deleteLinked(a, path, map[string]string{"request / user": "keep", "response / user": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.Nil(t, out["linked"])
	assert.Contains(t, clientCode(t, dir, "client"), "AdminOne(ctx context.Context, req UserCreateRequest) (*http.Empty, error)")
	assert.Empty(t, staleOf(a))
	buildBoth(t, dir)
}

// Файл клиента изменён на диске: не записан ни источник, ни клиент — и у правки, и у удаления (№36).
func TestSourceEditClientChangedOnDisk(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	get := sourceEndpoint(a, "get")
	path, body := "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"path": "/one/:id"})
	linked := a.ok("PUT", path, body)["linked"].(map[string]any)
	file := filepath.Join(dir, "order-service/client/user-service/client.go")
	touch := func() map[string]string {
		setEnv(t, file, readFile(t, file)+"\n// mine\n")
		return snapshot(t, dir)
	}

	written := touch()
	body["version"], body["choices"] = linked["version"], []any{}
	code, out := a.do("PUT", path, body)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, list(out["errors"])[0]["message"], "sources were reloaded")
	assert.Equal(t, written, snapshot(t, dir))

	path = "/api/endpoint/" + sourceEndpoint(a, "get")["id"].(string)
	linked = a.ok("DELETE", path, map[string]any{"preview": true})["linked"].(map[string]any)
	written = touch()
	code, _ = a.do("DELETE", path, map[string]any{"version": linked["version"]})
	assert.Equal(t, http.StatusConflict, code)
	assert.Equal(t, written, snapshot(t, dir))
	assert.Equal(t, "get", sourceEndpoint(a, "get")["name"])
}

// confirmError — единственная ошибка узла ждёт выбора: её поле.
func confirmError(t *testing.T, node map[string]any) string {
	t.Helper()
	errs := list(node["errors"])
	require.Len(t, errs, 1, "%v", node)
	require.Equal(t, true, errs[0]["confirm"], "%v", errs[0])
	assert.Contains(t, errs[0]["message"], "Other services will change")
	return errs[0]["name"].(string)
}

// Каскад: поле и endpoint выбрали ещё не записанный Dto. Он записан — черновики ждут выбора, повтор PUT
// открывает список, выбор пишет оба сервиса.
func TestCascadeWaitsForConfirmation(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	dto, file := uuid.New().String(), byName(t, list(service(a, "user-service")["responses"]), "name", "user")["id"].(string)
	a.ok("POST", "/api/dto/file/"+file, map[string]any{"id": dto, "name": "", "draft": true})
	profile, get := sourceField(a, "responses", "user", "profile"), sourceEndpoint(a, "get")
	fieldPath, endpointPath := "/api/field/"+profile["id"].(string), "/api/endpoint/"+get["id"].(string)
	a.ok("PUT", fieldPath, changed(profile, map[string]any{"dto_id": dto}))
	a.ok("PUT", endpointPath, changed(get, map[string]any{"response_id": dto}))
	client := snapshot(t, filepath.Join(dir, "order-service"))
	a.ok("PUT", "/api/dto/"+dto, map[string]any{"name": "card", "file_id": file})

	assert.Equal(t, client, snapshot(t, filepath.Join(dir, "order-service")))
	profile, get = sourceField(a, "responses", "user", "profile"), sourceEndpoint(a, "get")
	assert.Equal(t, "dto_id", confirmError(t, profile))
	assert.Equal(t, "response_id", confirmError(t, get))

	body := changed(profile, nil)
	assert.Equal(t, []string{
		"order-service: user-service / response / profile: deleted", "order-service: user-service / response / user / profile: changed",
	}, external(a.ok("PUT", fieldPath, body)))
	code, out := putLinked(a, fieldPath, body, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Empty(t, sourceField(a, "responses", "user", "profile")["errors"])
	assert.Regexp(t, "Profile +CardResponse", clientCode(t, dir, "response"))
	assert.Equal(t, "response_id", confirmError(t, sourceEndpoint(a, "get")))
	mustEdit(a, endpointPath, changed(get, nil), nil)
	assert.Contains(t, clientCode(t, dir, "client"), "(*CardResponse, error)")
	assert.NotContains(t, clientCode(t, dir, "response"), "UserResponse")
	buildBoth(t, dir)
}

// Новое поле path нужно клиенту (№45): черновик ждёт выбора, в том числе созданный из диалога; повтор
// PUT возвращает список, выбор записывает оба сервиса.
func TestNewPathFieldWaitsForConfirmation(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	dto := sourceDto(a, "requests", "user_get")["id"].(string)
	written := snapshot(t, dir)
	id := uuid.New().String()
	out := a.ok("POST", "/api/field/dto/"+dto, map[string]any{"id": id, "name": "org_id", "type": "int", "from_path": true})
	require.Equal(t, true, list(out["errors"])[0]["confirm"], "%v", out)
	assert.Equal(t, written, snapshot(t, dir))
	field := sourceField(a, "requests", "user_get", "org_id")
	assert.Equal(t, "sources", confirmError(t, field))
	assert.Equal(t, true, field["draft"])

	path, body := "/api/field/"+id, changed(field, nil)
	assert.Equal(t, []string{"order-service: user-service / request / user_get: changed"}, external(a.ok("PUT", path, body)))
	assert.Equal(t, written, snapshot(t, dir))
	mustEdit(a, path, body, nil)
	assert.Equal(t, []string{"id", "org_id", "verbose"}, sorted(clientFields(a, "requests/user_get")))
	buildBoth(t, dir)

	// черновик без path записывается сразу
	field = sourceField(a, "requests", "user_get", "verbose")
	mustEdit(a, "/api/field/"+field["id"].(string), changed(field, map[string]any{"from_query": false, "from_path": true}), nil)
	assert.Contains(t, clientCode(t, dir, "request"), `path:"verbose"`)
}

// Новый Dto из диалога endpoint: Dto записан, выбор меняет клиента и ждёт в черновике.
func TestEndpointDtoWaitsForConfirmation(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	get, file := sourceEndpoint(a, "get"), byName(t, list(service(a, "user-service")["responses"]), "name", "user")["id"].(string)
	client := snapshot(t, filepath.Join(dir, "order-service"))
	a.ok("POST", "/api/dto/endpoint/"+get["id"].(string), map[string]any{"id": uuid.New().String(), "section": "response", "name": "card", "file_id": file})
	assert.Contains(t, readFile(t, filepath.Join(dir, "user-service/api/response/user.go")), "type Card struct")
	assert.Equal(t, client, snapshot(t, filepath.Join(dir, "order-service")))
	assert.Equal(t, "response_id", confirmError(t, sourceEndpoint(a, "get")))
	mustEdit(a, "/api/endpoint/"+get["id"].(string), changed(sourceEndpoint(a, "get"), nil), nil)
	assert.Contains(t, clientCode(t, dir, "client"), "(*CardResponse, error)")

	// раздел был пуст
	ping := newNode(a, "/api/endpoint/controller/"+sourceController(a), map[string]any{"name": "ping", "method": "GET", "path": ""})
	mustChoose(a, "+user/ping")
	file = byName(t, list(service(a, "user-service")["responses"]), "name", "user")["id"].(string)
	a.ok("POST", "/api/dto/endpoint/"+ping, map[string]any{"id": uuid.New().String(), "section": "response", "name": "pong", "file_id": file})
	assert.Equal(t, "response_id", confirmError(t, sourceEndpoint(a, "ping")))
	mustEdit(a, "/api/endpoint/"+ping, changed(sourceEndpoint(a, "ping"), nil), nil)
	assert.Contains(t, clientCode(t, dir, "client"), "(*PongResponse, error)")

	// endpoint без клиентов — сразу
	create := sourceEndpoint(a, "create")
	file = byName(t, list(service(a, "user-service")["responses"]), "name", "user")["id"].(string)
	a.ok("POST", "/api/dto/endpoint/"+create["id"].(string), map[string]any{"id": uuid.New().String(), "section": "response", "name": "made", "file_id": file})
	assert.Equal(t, false, sourceEndpoint(a, "create")["draft"])
}

// Прежнее расхождение остаётся до кнопки: правка меняет только своё (№23).
func TestSourceEditKeepsOldStale(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	replaceInFile(t, filepath.Join(dir, "user-service/api/response/user.go"), "BornAt time.Time", "BornAt *string  ")
	reload(a)
	stale := []string{"field changed response / profile / born_at"}
	require.Equal(t, stale, staleOf(a))
	get := sourceEndpoint(a, "get")
	code, out := putLinked(a, "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"path": "/one/:id"}), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, stale, staleOf(a))
	assert.Contains(t, clientCode(t, dir, "client"), `"/api/user/one/:id"`)
	assert.Contains(t, clientCode(t, dir, "response"), "BornAt time.Time")
}

// Клиент не может принять правку: тип нового Dto maker не понял — ошибка до записи, ничего не изменено.
func TestSourceEditClientCannotFollow(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	file := byName(t, list(service(a, "user-service")["responses"]), "name", "user")["id"].(string)
	newField(a, newDto(a, file, "card"), map[string]any{"name": "born", "type": "datetime"})
	replaceInFile(t, filepath.Join(dir, "user-service/api/response/user.go"), "Born time.Time", "Born Birthday ")
	reload(a)
	written := snapshot(t, dir)
	get := sourceEndpoint(a, "get")
	code, out := a.do("PUT", "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"response_id": sourceDto(a, "responses", "card")["id"]}))
	assert.Equal(t, http.StatusBadRequest, code)
	require.NotEmpty(t, out["errors"], "%v", out)
	assert.Contains(t, list(out["errors"])[0]["message"], "client 'user-service' of service 'order-service': field 'response / card / born': unknown type")
	assert.Equal(t, written, snapshot(t, dir))
}

// Имя черновика endpoint меняет записанный Dto с автоименем, а с ним — клиента другого сервиса.
func TestDraftRenameFollowedByClient(t *testing.T) {
	a, dir := clientOfUser(t)
	create := sourceEndpoint(a, "create")
	file := byName(t, list(service(a, "user-service")["requests"]), "name", "user")["id"].(string)
	show := newDto(a, file, "user_show")
	a.ok("PUT", "/api/endpoint/"+create["id"].(string), changed(create, map[string]any{"request_id": show}))
	mustChoose(a, "+user/create")
	draft := uuid.New().String()
	body := map[string]any{"id": draft, "name": "show", "method": "", "path": "", "request_id": show, "draft": true}
	a.ok("POST", "/api/endpoint/controller/"+sourceController(a), body)

	body["name"] = "display"
	path, written := "/api/endpoint/"+draft, snapshot(t, dir)
	assert.Equal(t, map[string]string{"user-service / request / user_show": "user_display: rename/keep"}, clientRows(a, a.ok("PUT", path, body)))
	assert.Equal(t, written, snapshot(t, dir))
	code, out := putLinked(a, path, body, map[string]string{"user-service / request / user_show": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Contains(t, clientCode(t, dir, "request"), "// maker:dto=UserDisplay\ntype UserShowRequest struct")
	assert.Empty(t, staleOf(a))
	buildBoth(t, dir)
}

// Клиенты двух сервисов: в списке оба, записаны все три сервиса; файл одного изменён — не записан никто.
func TestSourceEditSeveralClients(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	cart := newNode(a, "/api/service", map[string]any{"name": "cart-service"})
	client := newNode(a, "/api/client/service/"+cart, map[string]any{"name": "user-service", "source_id": service(a, "user-service")["id"]})
	a.ok("PUT", "/api/client/"+client+"/selection", map[string]any{"items": []any{map[string]any{"id": sourceNode(a, "user/get"), "selected": true}}})
	cartCode := filepath.Join(dir, "cart-service/client/user-service/client.go")
	get := sourceEndpoint(a, "get")
	path, body := "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"path": "/one/:id"})
	out := a.ok("PUT", path, body)
	assert.Equal(t, []string{
		"cart-service: user-service / user_get: changed", "order-service: user-service / user_get: changed",
	}, sorted(external(out)))

	setEnv(t, cartCode, readFile(t, cartCode)+"\n// mine\n")
	written := snapshot(t, dir)
	body["version"], body["choices"] = out["linked"].(map[string]any)["version"], []any{}
	code, _ := a.do("PUT", path, body)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, written, snapshot(t, dir))

	get = sourceEndpoint(a, "get")
	mustEdit(a, "/api/endpoint/"+get["id"].(string), changed(get, map[string]any{"path": "/one/:id"}), nil)
	assert.Contains(t, clientCode(t, dir, "client"), `"/api/user/one/:id"`)
	assert.Contains(t, readFile(t, cartCode), `"/api/user/one/:id"`)
}

// Черновик ждал, пока не разомкнут круг Dto или не освободят имя: поле ошибки — то, что он меняет.
func TestDeferredEditNamesChangedField(t *testing.T) {
	a, _ := clientOfUser(t, "+user/get")
	user, profile := sourceDto(a, "responses", "user")["id"], sourceDto(a, "responses", "profile")["id"].(string)
	newField(a, profile, map[string]any{"name": "owners", "type": "object", "dto_id": user, "array": true})
	mustChoose(a, "+responses/profile/owners")
	owners := sourceField(a, "responses", "profile", "owners")
	require.NotEmpty(t, a.ok("PUT", "/api/field/"+owners["id"].(string), changed(owners, map[string]any{"array": false}))["errors"])
	field := sourceField(a, "responses", "user", "profile")
	code, out := putLinked(a, "/api/field/"+field["id"].(string), changed(field, map[string]any{"optional": true}), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, "type", confirmError(t, sourceField(a, "responses", "profile", "owners")))

	id, name := sourceField(a, "responses", "user", "id"), sourceField(a, "responses", "user", "name")
	require.NotEmpty(t, a.ok("PUT", "/api/field/"+id["id"].(string), changed(id, map[string]any{"name": "name"}))["errors"])
	code, out = putLinked(a, "/api/field/"+name["id"].(string), changed(name, map[string]any{"name": "title"}), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	errs := list(byName(t, list(sourceDto(a, "responses", "user")["fields"]), "id", id["id"].(string))["errors"])
	require.Len(t, errs, 1)
	assert.Equal(t, "name", errs[0]["name"])
	assert.Equal(t, true, errs[0]["confirm"])
}
