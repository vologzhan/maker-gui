package controller_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// twoServices — источник user-service с endpoint get (path, query, вложенный ответ) и create и сервис
// order-service с контроллером, который будет его вызывать. Ответ — id order-service.
func twoServices(t *testing.T, dir string) (*api, string) {
	t.Helper()
	a := newAPI(t, dir)
	source := newNode(a, "/api/service", map[string]any{"name": "user-service"})
	ctl := newNode(a, "/api/controller/service/"+source, map[string]any{"name": "user"})
	requests, responses := apiFile(a, "requests", "user")["id"].(string), apiFile(a, "responses", "user")["id"].(string)

	get := newDto(a, requests, "user_get")
	newField(a, get, map[string]any{"name": "id", "type": "int", "from_path": true})
	newField(a, get, map[string]any{"name": "verbose", "type": "bool", "from_query": true})
	create := newDto(a, requests, "user_create")
	newField(a, create, map[string]any{"name": "name", "type": "string", "from_body": true})
	profile := newDto(a, responses, "profile")
	newField(a, profile, map[string]any{"name": "born_at", "type": "datetime"})
	user := newDto(a, responses, "user")
	newField(a, user, map[string]any{"name": "id", "type": "int"})
	newField(a, user, map[string]any{"name": "name", "type": "string"})
	newField(a, user, map[string]any{"name": "profile", "type": "object", "dto_id": profile})
	newNode(a, "/api/endpoint/controller/"+ctl, map[string]any{"name": "get", "method": "GET", "path": "/:id", "request_id": get, "response_id": user})
	newNode(a, "/api/endpoint/controller/"+ctl, map[string]any{"name": "create", "method": "POST", "path": "", "request_id": create, "response_id": user})

	owner := newNode(a, "/api/service", map[string]any{"name": "order-service"})
	newNode(a, "/api/controller/service/"+owner, map[string]any{"name": "order"})

	return a, owner
}

func service(a *api, name string) map[string]any {
	a.t.Helper()
	return byName(a.t, services(a), "name", name)
}

func userServiceClient(a *api) map[string]any {
	a.t.Helper()
	return byName(a.t, list(service(a, "order-service")["clients"]), "source", "user-service")
}

// sourceNode — id endpoint источника `<контроллер>/<endpoint>` или поля `<раздел>/<dto>/<поле>`.
func sourceNode(a *api, path string) string {
	a.t.Helper()
	parts, source := strings.Split(path, "/"), service(a, "user-service")
	if len(parts) == 2 {
		ctl := byName(a.t, list(source["controllers"]), "name", parts[0])
		return byName(a.t, list(ctl["endpoints"]), "name", parts[1])["id"].(string)
	}
	file := byName(a.t, list(source[parts[0]]), "name", "user")
	dto := byName(a.t, list(file["dtos"]), "name", parts[1])
	return byName(a.t, list(dto["fields"]), "name", parts[2])["id"].(string)
}

// clientFields — поля Dto клиента `<раздел>/<dto>`.
func clientFields(a *api, path string) []string {
	a.t.Helper()
	section, dto, _ := strings.Cut(path, "/")
	out := []string{}
	for _, d := range list(list(userServiceClient(a)[section])[0]["dtos"]) {
		if d["name"] != dto {
			continue
		}
		for _, f := range list(d["fields"]) {
			out = append(out, f["name"].(string))
		}
	}
	return out
}

func createClient(a *api, owner string, body map[string]any) (int, map[string]any) {
	a.t.Helper()
	out := map[string]any{"id": uuid.New().String(), "name": "user-service", "source_id": service(a, "user-service")["id"]}
	for k, v := range body {
		out[k] = v
	}
	return a.do("POST", "/api/client/service/"+owner, out)
}

func mustCreateClient(a *api, owner string) string {
	a.t.Helper()
	code, out := createClient(a, owner, nil)
	require.Equal(a.t, http.StatusOK, code, "%v", out)
	require.Equal(a.t, noErrors, out)
	return userServiceClient(a)["id"].(string)
}

// choose отмечает (+) и снимает (-) узлы источника одним запросом.
func choose(a *api, items ...string) (int, map[string]any) {
	a.t.Helper()
	body := []map[string]any{}
	for _, item := range items {
		body = append(body, map[string]any{"id": sourceNode(a, item[1:]), "selected": item[0] == '+'})
	}
	return a.do("PUT", "/api/client/"+userServiceClient(a)["id"].(string)+"/selection", map[string]any{"items": body})
}

func mustChoose(a *api, items ...string) {
	a.t.Helper()
	code, out := choose(a, items...)
	require.Equal(a.t, http.StatusOK, code, "%v", out)
	require.Equal(a.t, noErrors, out)
}

func reload(a *api) { a.ok("POST", "/api/service/reload", nil) }

func setEnv(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

const userServiceGet = `package user_service

import (
	"context"

	"github.com/vologzhan/order-service/util/http"
)

// maker:endpoint=user/get
func (c *Client) UserGet(ctx context.Context, req UserGetRequest) (*UserResponse, error) {
	return http.Call[UserResponse](ctx, c.http, http.MethodGet, "/api/user/:id", req)
}
`

// Клиент создан и выбран endpoint с полями path, query и вложенным ответом: код как в SCHEMA.md, сервис
// собирается, повтор запроса файлы не меняет, источник не тронут.
func TestClientOfService(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	source := snapshot(t, filepath.Join(dir, "user-service"))
	mustCreateClient(a, owner)

	c := userServiceClient(a)
	for key, want := range map[string]any{
		"name": "user-service", "source_id": service(a, "user-service")["id"], "url": "http://localhost:8080",
		"timeout_ms": 10000.0, "retries": 0.0, "endpoints": []any{}, "stale": []any{}, "draft": false, "errors": []any{},
	} {
		assert.Equal(t, want, c[key], key)
	}
	for _, name := range []string{".env", ".env.example"} {
		assert.Contains(t, readFile(t, filepath.Join(dir, "order-service", name)), "\nUSER_SERVICE_URL=http://localhost:8080\n")
	}

	mustChoose(a, "+user/get")
	folder := filepath.Join(dir, "order-service/client/user-service")
	assert.Equal(t, userServiceGet, readFile(t, filepath.Join(folder, "client.go")))
	assert.Equal(t, `package user_service

// maker:dto=UserGet
type UserGetRequest struct {
	Id      int  `+"`path:\"id\" json:\"-\"`"+`
	Verbose bool `+"`query:\"verbose\" json:\"-\"`"+`
}
`, readFile(t, filepath.Join(folder, "request.go")))
	assert.Equal(t, `package user_service

import "time"

// maker:dto=Profile
type ProfileResponse struct {
	BornAt time.Time `+"`json:\"born_at\"`"+`
}

// maker:dto=User
type UserResponse struct {
	Id      int             `+"`json:\"id\"`"+`
	Name    string          `+"`json:\"name\"`"+`
	Profile ProfileResponse `+"`json:\"profile\"`"+`
}
`, readFile(t, filepath.Join(folder, "response.go")))

	written := snapshot(t, dir)
	mustChoose(a, "+user/get")
	assert.Equal(t, written, snapshot(t, dir))
	assert.Equal(t, source, snapshot(t, filepath.Join(dir, "user-service")))

	c = userServiceClient(a)
	assert.Equal(t, sourceNode(a, "user/get"), list(c["endpoints"])[0]["source_id"])
	dto := byName(t, list(list(c["responses"])[0]["dtos"]), "name", "user")
	assert.Equal(t, sourceNode(a, "responses/user/name"), byName(t, list(dto["fields"]), "name", "name")["source_id"])
	assert.NotNil(t, dto["source_id"])

	// методы и поля — в порядке источника, а не выбора
	mustChoose(a, "-responses/user/id", "-user/get", "+user/create")
	mustChoose(a, "+user/get", "+responses/user/id")
	assert.Equal(t, []string{"id", "name", "profile"}, clientFields(a, "responses/user"))
	assert.Equal(t, "user_get", list(userServiceClient(a)["endpoints"])[0]["name"])
	if !testing.Short() {
		goServiceBuild(t, filepath.Join(dir, "order-service"))
	}

	before := stableTree(userServiceClient(a))
	reload(a)
	assert.Equal(t, withoutSources(before), withoutSources(stableTree(userServiceClient(a))))
	mustChoose(a, "+user/get", "+user/create")
}

// withoutSources — узел без id источника: их меняет перечитывание.
func withoutSources(v any) any {
	switch v := v.(type) {
	case []any:
		out := []any{}
		for _, item := range v {
			out = append(out, withoutSources(item))
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, value := range v {
			if key == "source_id" {
				out[key] = value != nil
				continue
			}
			out[key] = withoutSources(value)
		}
		return out
	}
	return v
}

// Снятое поле уходит из struct вместе с вложенным Dto; поле path снять нельзя; нет такого узла — ошибка.
func TestClientSelectionOfFields(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	id := mustCreateClient(a, owner)
	mustChoose(a, "+user/get", "-responses/user/profile", "-requests/user_get/verbose")
	assert.Equal(t, []string{"id", "name"}, clientFields(a, "responses/user"))
	assert.Equal(t, []string{"id"}, clientFields(a, "requests/user_get"))
	assert.Empty(t, clientFields(a, "responses/profile"))
	assert.Empty(t, userServiceClient(a)["stale"])
	mustChoose(a, "+responses/user/profile")
	assert.Equal(t, []string{"born_at"}, clientFields(a, "responses/profile"))

	ctl := byName(t, list(service(a, "user-service")["controllers"]), "name", "user")["id"].(string)
	draft := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctl, map[string]any{"id": draft, "name": "", "method": "GET", "path": "", "draft": true})
	written := snapshot(t, dir)
	code, out := choose(a, "-requests/user_get/id")
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "items", list(out["errors"])[0]["name"])
	for _, foreign := range []string{draft, uuid.New().String()} {
		code, out := a.do("PUT", "/api/client/"+id+"/selection", map[string]any{"items": []any{
			map[string]any{"id": sourceNode(a, "user/create"), "selected": true}, map[string]any{"id": foreign, "selected": true},
		}})
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, "items", list(out["errors"])[0]["name"])
	}
	assert.Equal(t, written, snapshot(t, dir))
}

func staleOf(a *api) []string {
	a.t.Helper()
	out := []string{}
	for _, s := range list(userServiceClient(a)["stale"]) {
		out = append(out, strings.Join([]string{s["kind"].(string), s["change"].(string), s["text"].(string)}, " "))
	}
	return out
}

// Источник изменён мимо maker-gui: новое поле клиента не меняет, пропавшее и изменившееся видны, кнопка их
// исправляет. Код, вписанный руками, — тоже расхождение (№47). Источника нет — обновить нельзя.
func TestClientStale(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	id := mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	response := filepath.Join(dir, "user-service/api/response/user.go")

	replaceInFile(t, response, "type User struct {\n", "type User struct {\n\tAge int `json:\"age\"`\n")
	reload(a)
	assert.Empty(t, staleOf(a))

	replaceInFile(t, response, "\tName ", "\tTitle ")
	replaceInFile(t, response, "`json:\"name\"`", "`json:\"full_title\"`")
	replaceInFile(t, response, "BornAt time.Time", "BornAt *string  ")
	replaceInFile(t, filepath.Join(dir, "user-service/api/controller/user/di.go"), `"/:id"`, `"/one/:id"`)
	replaceInFile(t, filepath.Join(dir, "order-service/client/user-service/response.go"), "type UserResponse struct {\n", "type UserResponse struct {\n\tExtra int `json:\"extra\"`\n")
	reload(a)
	assert.Equal(t, []string{
		"endpoint changed user / get", "field changed response / profile / born_at",
		"field removed response / user / extra", "field removed response / user / name",
	}, staleOf(a))
	id = userServiceClient(a)["id"].(string)
	assert.Equal(t, noErrors, a.ok("POST", "/api/client/"+id+"/refresh", nil))
	assert.Empty(t, staleOf(a))
	assert.Equal(t, []string{"id", "profile"}, clientFields(a, "responses/user"))
	assert.Contains(t, readFile(t, filepath.Join(dir, "order-service/client/user-service/client.go")), `"/api/user/one/:id"`)
	written := snapshot(t, dir)
	a.ok("POST", "/api/client/"+id+"/refresh", nil)
	assert.Equal(t, written, snapshot(t, dir))
	if !testing.Short() {
		goServiceBuild(t, filepath.Join(dir, "order-service"))
	}

	require.NoError(t, os.RemoveAll(filepath.Join(dir, "user-service")))
	reload(a)
	c := userServiceClient(a)
	assert.Nil(t, c["source_id"])
	assert.Equal(t, "user-service", c["source"])
	assert.Equal(t, []string{"service removed user-service"}, staleOf(a))
	code, _ := a.do("POST", "/api/client/"+c["id"].(string)+"/refresh", nil)
	assert.Equal(t, http.StatusBadRequest, code)
}

// Типы источника, которых maker не понял, в клиента не записываются: ошибка до записи.
func TestClientSourceUnknownTypes(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	mustCreateClient(a, owner)
	replaceInFile(t, filepath.Join(dir, "user-service/api/response/user.go"), "BornAt time.Time", "BornAt Birthday ")
	replaceInFile(t, filepath.Join(dir, "user-service/api/controller/user/create.go"), "request.UserCreate", "request.Gone")
	reload(a)

	written := snapshot(t, dir)
	for item, text := range map[string]string{"+user/get": "born_at", "+user/create": "user / create"} {
		code, out := choose(a, item)
		assert.Equal(t, http.StatusBadRequest, code)
		require.NotEmpty(t, out["errors"], "%v", out)
		assert.Equal(t, "items", list(out["errors"])[0]["name"])
		assert.Contains(t, list(out["errors"])[0]["message"], text)
	}
	assert.Equal(t, written, snapshot(t, dir))
}

// Адрес — порт источника из .env, без него — из .env.example; нет нигде — ошибка поля url.
func TestClientSourcePort(t *testing.T) {
	cases := map[string]struct {
		env, example, want string
	}{
		"env":                {"HTTP_PORT=8111\n", "HTTP_PORT=8222\n", "8111"},
		"no value in env":    {"HTTP_PORT=\n", "HTTP_PORT=8222\n", "8222"},
		"quoted":             {"HTTP_PORT=\"8111\"\n", "", "8111"},
		"no env":             {"-", "HTTP_PORT=8222\n", "8222"},
		"no port":            {"A=1\n", "HTTP_PORT=x\n", ""},
		"no files":           {"-", "-", ""},
		"last line in a row": {"HTTP_PORT=8111\nHTTP_PORT=8112\n", "", "8112"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a, owner := twoServices(t, dir)
			for file, content := range map[string]string{".env": c.env, ".env.example": c.example} {
				path := filepath.Join(dir, "user-service", file)
				if content == "-" {
					require.NoError(t, os.Remove(path))
				} else {
					setEnv(t, path, content)
				}
			}
			reload(a)
			owner = service(a, "order-service")["id"].(string)
			written := snapshot(t, dir)

			code, out := createClient(a, owner, nil)
			if c.want != "" {
				require.Equal(t, http.StatusOK, code, "%v", out)
				assert.Equal(t, "http://localhost:"+c.want, userServiceClient(a)["url"])
				return
			}
			assert.Equal(t, http.StatusBadRequest, code)
			require.Len(t, out["errors"], 1)
			assert.Equal(t, "url", list(out["errors"])[0]["name"])
			assert.Contains(t, list(out["errors"])[0]["message"], "HTTP_PORT")
			assert.Equal(t, written, snapshot(t, dir))
			assert.Empty(t, service(a, "order-service")["clients"])

			code, _ = createClient(a, owner, map[string]any{"url": "http://users:80"})
			assert.Equal(t, http.StatusOK, code)
		})
	}
}

// Неподходящие имя и источник — ошибка поля, ничего не записано.
func TestClientCreateErrors(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	for _, name := range []string{".env", ".env.example"} {
		path := filepath.Join(dir, "order-service", name)
		setEnv(t, path, readFile(t, path)+"BILLING_URL=http://b\n")
	}
	empty := newNode(a, "/api/service", map[string]any{"name": "empty"})
	require.NoError(t, os.Remove(filepath.Join(dir, "empty/api/controller/di.go")))
	old := newNode(a, "/api/service", map[string]any{"name": "old"})
	require.NoError(t, os.RemoveAll(filepath.Join(dir, "old/client")))
	reload(a)
	ids := map[string]any{}
	for _, s := range services(a) {
		ids[s["name"].(string)] = s["id"]
	}
	owner, old, empty = ids["order-service"].(string), ids["old"].(string), ids["empty"].(string)
	draft := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": draft, "name": "", "draft": true})
	written := snapshot(t, dir)

	for _, c := range []struct {
		body  map[string]any
		field string
	}{
		{map[string]any{"name": "type"}, "name"},
		{map[string]any{"name": "1c"}, "name"},
		{map[string]any{"name": "User"}, "name"},
		{map[string]any{"name": ""}, "name"},
		{map[string]any{"name": "billing"}, "name"},
		{map[string]any{"url": "users"}, "url"},
		{map[string]any{"source_id": owner}, "source_id"},
		{map[string]any{"source_id": empty}, "source_id"},
		{map[string]any{"source_id": draft}, "source_id"},
		{map[string]any{"source_id": uuid.New().String()}, "source_id"},
	} {
		code, out := createClient(a, owner, c.body)
		assert.Equal(t, http.StatusBadRequest, code, "%v", c.body)
		require.Len(t, out["errors"], 1, "%v: %v", c.body, out)
		assert.Equal(t, c.field, list(out["errors"])[0]["name"], "%v", c.body)
	}
	code, out := createClient(a, old, nil)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, out["message"], "client/di.go")
	code, _ = createClient(a, uuid.New().String(), nil)
	assert.Equal(t, http.StatusNotFound, code)
	assert.Equal(t, written, snapshot(t, dir))

	mustCreateClient(a, owner)
	written = snapshot(t, dir)
	code, out = createClient(a, owner, map[string]any{"name": "second"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "source_id", list(out["errors"])[0]["name"])
	code, out = createClient(a, owner, map[string]any{"source_id": ids["old"]})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "name", list(out["errors"])[0]["name"])
	assert.Equal(t, written, snapshot(t, dir))
}

func clientBody(c map[string]any, change map[string]any) map[string]any {
	out := map[string]any{"name": c["name"], "url": c["url"], "timeout_ms": c["timeout_ms"], "retries": c["retries"]}
	for k, v := range change {
		out[k] = v
	}
	return out
}

// Настройки клиента: верные пишутся, ошибочные ждут в черновике; строки клиента в .env владельца нет — PUT
// дописывает её, самого .env нет — не появляется.
func TestClientSettings(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	env := filepath.Join(dir, "order-service/.env")
	content := readFile(t, env)
	require.NoError(t, os.Remove(env))
	reload(a)
	owner = service(a, "order-service")["id"].(string)
	mustCreateClient(a, owner)
	assert.NoFileExists(t, env)

	setEnv(t, env, content)
	reload(a)
	c := userServiceClient(a)
	path := "/api/client/" + c["id"].(string)
	assert.Equal(t, noLinks, a.ok("PUT", path, clientBody(c, nil)))
	assert.Contains(t, readFile(t, env), "\nUSER_SERVICE_URL=http://localhost:8080\n")

	assert.Equal(t, noLinks, a.ok("PUT", path, clientBody(c, map[string]any{"url": "http://users", "timeout_ms": 5, "retries": 1})))
	assert.Contains(t, readFile(t, env), "\nUSER_SERVICE_URL=http://users\n")
	c = userServiceClient(a)
	assert.Equal(t, []any{"http://users", 5.0, 1.0, false}, []any{c["url"], c["timeout_ms"], c["retries"], c["draft"]})

	written := snapshot(t, dir)
	// последнее значение остаётся в черновике: порядок важен
	for _, bad := range []struct {
		field string
		value any
	}{{"url", ""}, {"timeout_ms", 0}, {"retries", -1}} {
		out := a.ok("PUT", path, clientBody(c, map[string]any{bad.field: bad.value}))
		require.Len(t, out["errors"], 1, "%v", out)
		assert.Equal(t, bad.field, list(out["errors"])[0]["name"])
	}
	assert.Equal(t, written, snapshot(t, dir))
	draft := userServiceClient(a)
	assert.Equal(t, true, draft["draft"])
	assert.NotEmpty(t, draft["errors"])

	// черновик переживает перечитывание и удаление из-под него настроек не меняет
	reload(a)
	c = userServiceClient(a)
	assert.Equal(t, true, c["draft"])
	path = "/api/client/" + c["id"].(string)
	// ошибка настроек: нового имени не спрашивают, оно ждёт в черновике вместе с ними
	out := a.ok("PUT", path, clientBody(c, map[string]any{"name": "people"}))
	assert.Nil(t, out["linked"])
	assert.Equal(t, "retries", list(out["errors"])[0]["name"])
	a.ok("PUT", path, clientBody(c, map[string]any{"url": "http://users", "timeout_ms": 5, "retries": 1}))
	assert.Equal(t, false, userServiceClient(a)["draft"])
	assert.Equal(t, written, snapshot(t, dir))
}

// Черновик клиента: ошибки имени ждут исправления, родитель — сервис; удаляется без следа на диске.
func TestClientDraft(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	written := snapshot(t, dir)
	code, out := createClient(a, owner, map[string]any{"name": "", "draft": true})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, requiredName(), out)
	c := userServiceClient(a)
	assert.Equal(t, []any{true, "", "", []any{}}, []any{c["draft"], c["name"], c["saved_name"], c["endpoints"]})
	assert.Equal(t, service(a, "user-service")["id"], c["source_id"])
	code, _ = a.do("PUT", "/api/client/"+c["id"].(string)+"/selection", map[string]any{"items": []any{}})
	assert.Equal(t, http.StatusBadRequest, code)
	code, _ = createClient(a, owner, map[string]any{"name": "second"})
	assert.Equal(t, http.StatusBadRequest, code)

	reload(a)
	c = userServiceClient(a)
	a.ok("DELETE", "/api/client/"+c["id"].(string), nil)
	assert.Empty(t, service(a, "order-service")["clients"])
	assert.Equal(t, written, snapshot(t, dir))

	owner = service(a, "order-service")["id"].(string)
	createClient(a, owner, map[string]any{"name": "", "draft": true})
	c = userServiceClient(a)
	assert.Equal(t, noLinks, a.ok("PUT", "/api/client/"+c["id"].(string), clientBody(c, map[string]any{"name": "users"})))
	c = userServiceClient(a)
	assert.Equal(t, []any{false, "users", "http://localhost:8080"}, []any{c["draft"], c["saved_name"], c["url"]})

	// сервис удалён вместе с клиентами
	a.ok("DELETE", "/api/service/"+owner, nil)
	code, _ = a.do("DELETE", "/api/client/"+c["id"].(string), nil)
	assert.Equal(t, http.StatusNotFound, code)
}

// Удаление клиента возвращает файлы сервиса к прежним; повтор — 404.
func TestClientDelete(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	written := snapshot(t, dir)
	id := mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	code, _ := a.do("DELETE", "/api/client/"+id, nil)
	assert.Equal(t, http.StatusNoContent, code)
	assert.Equal(t, written, snapshot(t, dir))
	code, _ = a.do("DELETE", "/api/client/"+id, nil)
	assert.Equal(t, http.StatusNotFound, code)
}

// У метода меняются только таймаут и повторы; пусто — значение клиента. Снятый метод уносит свой черновик.
func TestClientMethodSettings(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	file := filepath.Join(dir, "order-service/client/user-service/client.go")
	plain := readFile(t, file)
	put := func(change map[string]any) (int, map[string]any) {
		m := list(userServiceClient(a)["endpoints"])[0]
		body := map[string]any{}
		for _, key := range []string{"name", "method", "path", "request_id", "response_id", "timeout_ms", "retries"} {
			body[key] = m[key]
		}
		for k, v := range change {
			body[k] = v
		}
		return a.do("PUT", "/api/endpoint/"+m["id"].(string), body)
	}

	_, out := put(map[string]any{"timeout_ms": 50, "retries": 0})
	assert.Equal(t, noLinks, out)
	assert.Contains(t, readFile(t, file), `req, http.Timeout(50*time.Millisecond), http.Retries(0))`)
	mustChoose(a, "+user/create")
	assert.Contains(t, readFile(t, file), `req, http.Timeout(50*time.Millisecond), http.Retries(0))`)
	mustChoose(a, "-user/create")
	put(map[string]any{"timeout_ms": nil, "retries": nil})
	assert.Equal(t, plain, readFile(t, file))

	for key, value := range map[string]any{"name": "other", "method": "POST", "path": "/x", "request_id": nil} {
		code, _ := put(map[string]any{key: value})
		assert.Equal(t, http.StatusBadRequest, code, key)
	}
	assert.Empty(t, list(userServiceClient(a)["endpoints"])[0]["errors"])

	code, out := put(map[string]any{"timeout_ms": 0})
	assert.Equal(t, http.StatusOK, code)
	require.Len(t, out["errors"], 1)
	assert.Equal(t, "timeout_ms", list(out["errors"])[0]["name"])
	reload(a)
	m := list(userServiceClient(a)["endpoints"])[0]
	assert.Equal(t, []any{true, 0.0, "user_get"}, []any{m["draft"], m["timeout_ms"], m["name"]})
	assert.Equal(t, "timeout_ms", list(m["errors"])[0]["name"])
	assert.Equal(t, plain, readFile(t, file))
	mustChoose(a, "-user/get")
	assert.Empty(t, userServiceClient(a)["endpoints"])
	mustChoose(a, "+user/get")
	assert.Equal(t, false, list(userServiceClient(a)["endpoints"])[0]["draft"])
}

// Методы, файлы, Dto и поля клиента через свои маршруты не меняются: ошибка с именем клиента.
func TestClientPartsAreNotEditable(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	client := mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	c := userServiceClient(a)
	method := list(c["endpoints"])[0]["id"].(string)
	file := list(c["responses"])[0]
	dto := list(file["dtos"])[0]
	field := list(dto["fields"])[0]["id"].(string)
	id := uuid.New().String()
	written := snapshot(t, dir)

	for _, r := range []struct {
		method, path string
		body         map[string]any
	}{
		{"POST", "/api/endpoint/controller/" + client, map[string]any{"id": id, "name": "x", "method": "GET"}},
		{"DELETE", "/api/endpoint/" + method, nil},
		{"PUT", "/api/dto-file/" + file["id"].(string), map[string]any{"name": "x"}},
		{"DELETE", "/api/dto-file/" + file["id"].(string), map[string]any{}},
		{"POST", "/api/dto/file/" + file["id"].(string), map[string]any{"id": id, "name": "x"}},
		{"PUT", "/api/dto/" + dto["id"].(string), map[string]any{"name": "x"}},
		{"DELETE", "/api/dto/" + dto["id"].(string), map[string]any{}},
		{"POST", "/api/dto/endpoint/" + method, map[string]any{"id": id, "section": "response", "name": "x", "file_id": file["id"]}},
		{"POST", "/api/dto/name", map[string]any{"endpoint_id": method, "section": "response"}},
		{"POST", "/api/field/dto/" + dto["id"].(string), map[string]any{"id": id, "name": "x", "type": "int"}},
		{"PUT", "/api/field/" + field, map[string]any{"name": "x", "type": "int"}},
		{"DELETE", "/api/field/" + field, nil},
	} {
		code, out := a.do(r.method, r.path, r.body)
		assert.Equal(t, http.StatusBadRequest, code, "%s %s", r.method, r.path)
		assert.Contains(t, out["message"], "client 'user-service'", "%s %s", r.method, r.path)
	}
	assert.Equal(t, written, snapshot(t, dir))
	assert.Equal(t, c, userServiceClient(a))
}

// Файл клиента изменён на диске после чтения — 409, ничего не записано, исходники перечитаны.
func TestClientChangedOnDisk(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	path := filepath.Join(dir, "order-service/client/user-service/response.go")
	setEnv(t, path, readFile(t, path)+"\n// manual\n")
	written := snapshot(t, dir)

	code, _ := choose(a, "+user/create", "-responses/user/name")
	assert.Equal(t, http.StatusConflict, code)
	assert.Equal(t, written, snapshot(t, dir))
	assert.Len(t, userServiceClient(a)["endpoints"], 1)
	mustChoose(a, "+user/create", "-responses/user/name")
	assert.Contains(t, readFile(t, path), "// manual")
}

// Имена полей, которых нет в записи snake_case, доходят до клиента как есть.
func TestClientWireNames(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	response := filepath.Join(dir, "user-service/api/response/user.go")
	replaceInFile(t, response, "`json:\"name\"`", "`json:\"fullName,omitempty\"`")
	replaceInFile(t, response, "`json:\"id\"`", "`json:\"address_2\"`")
	request := filepath.Join(dir, "user-service/api/request/user.go")
	replaceInFile(t, request, "`query:\"verbose\" json:\"-\"`", "`header:\"\" json:\"-\"`")
	reload(a)
	mustCreateClient(a, service(a, "order-service")["id"].(string))
	_ = owner
	mustChoose(a, "+user/get")
	assert.Empty(t, staleOf(a))
	reload(a)
	assert.Empty(t, staleOf(a))
	code := readFile(t, filepath.Join(dir, "order-service/client/user-service/response.go"))
	assert.Contains(t, code, `json:"fullName"`)
	assert.Contains(t, code, `json:"address_2"`)
	assert.Contains(t, readFile(t, filepath.Join(dir, "order-service/client/user-service/request.go")), `header:"Verbose"`)
}

// Клиент черновика сервиса ждёт его записи; у сервиса фиксированного набора клиентов не бывает (№35).
func TestClientUnderServiceDraft(t *testing.T) {
	dir := t.TempDir()
	a, _ := twoServices(t, dir)
	draft := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": draft, "name": "", "draft": true})
	code, out := createClient(a, draft, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	a.ok("PUT", "/api/service/"+draft, map[string]any{"name": "billing"})
	c := list(service(a, "billing")["clients"])[0]
	assert.Equal(t, []any{"user-service", false}, []any{c["saved_name"], c["draft"]})
	assert.FileExists(t, filepath.Join(dir, "billing/client/user-service/di.go"))

	self := newSelfAPI(t)
	s := services(self)[0]
	code, _ = self.do("POST", "/api/client/service/"+s["id"].(string), map[string]any{"id": draft, "name": "x", "source_id": s["id"]})
	assert.Equal(t, http.StatusBadRequest, code)
}

// Таймаут и повторы в коде — не числа: порядок ошибок у клиента и метода постоянен.
func TestClientUnreadableSettingsOrder(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	folder := filepath.Join(dir, "order-service/client/user-service")
	replaceInFile(t, filepath.Join(folder, "di.go"), "http.Timeout(10000*time.Millisecond), http.Retries(0)", "http.Timeout(limit*time.Millisecond), http.Retries(times)")
	replaceInFile(t, filepath.Join(folder, "client.go"), "req)\n", "req, http.Timeout(limit*time.Millisecond), http.Retries(times))\n")
	reload(a)
	for range 20 {
		c := userServiceClient(a)
		for _, node := range []map[string]any{c, list(c["endpoints"])[0]} {
			require.Equal(t, []string{"timeout_ms", "retries"}, fieldErrorNames(node))
		}
	}
}

// Правка поля в UI сохраняет теги, которых UI не знает (№49): и в сервисе, и в клиенте к нему.
func TestFieldEditKeepsForeignTags(t *testing.T) {
	dir := t.TempDir()
	a, _ := twoServices(t, dir)
	response := filepath.Join(dir, "user-service/api/response/user.go")
	request := filepath.Join(dir, "user-service/api/request/user.go")
	replaceInFile(t, response, "`json:\"name\"`", "`json:\"name,omitempty\" validate:\"oneof=a b\" query:\"n\"`")
	replaceInFile(t, request, "`query:\"verbose\" json:\"-\"`", "`query:\"verbose\" json:\"-\" validate:\"required\"`")
	reload(a)
	mustCreateClient(a, service(a, "order-service")["id"].(string))
	mustChoose(a, "+user/get")
	clientResponse := filepath.Join(dir, "order-service/client/user-service/response.go")
	replaceInFile(t, clientResponse, "`json:\"name\"`", "`json:\"name\" example:\"Bob\"`")
	reload(a)

	saved(a, "/api/field/"+sourceNode(a, "responses/user/name"), map[string]any{"name": "title", "type": "int"}, nil)
	assert.Regexp(t, "Title +int +`json:\"title,omitempty\" validate:\"oneof=a b\" query:\"n\"`", readFile(t, response))
	assert.Regexp(t, "Title +int +`json:\"title\" example:\"Bob\"`", readFile(t, clientResponse))
	saved(a, "/api/field/"+sourceNode(a, "requests/user_get/verbose"), map[string]any{"name": "verbose", "type": "bool", "from_body": true}, nil)
	assert.Contains(t, readFile(t, request), "`json:\"verbose\" validate:\"required\"`")
}

// У Dto клиента потеряна строка maker:dto: обновление создаёт его под прежним именем, ручной код собирается.
func TestClientRefreshKeepsDtoName(t *testing.T) {
	dir := t.TempDir()
	a, owner := twoServices(t, dir)
	mustCreateClient(a, owner)
	mustChoose(a, "+user/get")
	clientResponse := filepath.Join(dir, "order-service/client/user-service/response.go")
	before := readFile(t, clientResponse)
	for _, dto := range []string{"User", "Profile"} {
		replaceInFile(t, clientResponse, "// maker:dto="+dto+"\n", "")
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "order-service/client/user-service/manual.go"),
		[]byte("package user_service\n\nfunc title(r UserResponse) (string, ProfileResponse) { return r.Name, r.Profile }\n"), 0o644))
	reload(a)
	id := userServiceClient(a)["id"].(string)
	require.NotEmpty(t, staleOf(a))
	assert.Equal(t, noErrors, a.ok("POST", "/api/client/"+id+"/refresh", nil))
	assert.Equal(t, before, readFile(t, clientResponse))
	reload(a)
	assert.Empty(t, staleOf(a))
	goServiceBuild(t, filepath.Join(dir, "order-service"))
}
