package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func breedClient(a *api) map[string]any {
	a.t.Helper()
	return byName(a.t, list(service(a, "shop")["clients"]), "name", "breed-service")
}

func clientFile(c map[string]any, section string) string {
	return list(c[section])[0]["id"].(string)
}

func clientDto(a *api, section, name string) map[string]any {
	a.t.Helper()
	return byName(a.t, list(list(breedClient(a)[section])[0]["dtos"]), "name", name)
}

func clientMethod(a *api, name string) map[string]any {
	a.t.Helper()
	return byName(a.t, list(breedClient(a)["endpoints"]), "name", name)
}

func methodBody(m map[string]any, change map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"name", "method", "path", "request_id", "response_id", "timeout_ms", "retries"} {
		out[key] = m[key]
	}
	for k, v := range change {
		out[k] = v
	}
	return out
}

// manualClient — сервис shop с контроллером item и ручным клиентом breed-service: метод breed_create с
// Request (поле name) и Response (вложенный Dto kind).
func manualClient(t *testing.T) (a *api, dir, serviceId string) {
	t.Helper()
	dir = t.TempDir()
	a = newAPI(t, dir)
	serviceId, _ = newShop(t, a)
	id := newNode(a, "/api/client/service/"+serviceId, map[string]any{"name": "breed-service", "url": "http://localhost:9000"})
	c := breedClient(a)
	require.Equal(t, id, c["id"])

	create := newDto(a, clientFile(c, "requests"), "breed_create")
	newField(a, create, map[string]any{"name": "name", "type": "string", "from_body": true})
	kind := newDto(a, clientFile(c, "responses"), "kind")
	newField(a, kind, map[string]any{"name": "title", "type": "string"})
	breed := newDto(a, clientFile(c, "responses"), "breed")
	newField(a, breed, map[string]any{"name": "id", "type": "int"})
	newField(a, breed, map[string]any{"name": "kind", "type": "object", "dto_id": kind})
	newNode(a, "/api/endpoint/controller/"+id, map[string]any{
		"name": "breed_create", "method": "POST", "path": "/v1/breed", "request_id": create, "response_id": breed, "timeout_ms": 500, "retries": 2,
	})

	return a, dir, serviceId
}

// Ручной клиент: метод с Request и Response и вложенный Dto — код как в SCHEMA.md без ссылок на источник,
// сервис собирается, дерево после перечитывания то же.
func TestManualClient(t *testing.T) {
	a, dir, _ := manualClient(t)
	folder := filepath.Join(dir, "shop/client/breed-service")
	assert.Equal(t, `package breed_service

import (
	"context"
	"time"

	"github.com/vologzhan/shop/util/http"
)

func (c *Client) BreedCreate(ctx context.Context, req BreedCreateRequest) (*BreedResponse, error) {
	return http.Call[BreedResponse](ctx, c.http, http.MethodPost, "/v1/breed", req, http.Timeout(500*time.Millisecond), http.Retries(2))
}
`, readFile(t, filepath.Join(folder, "client.go")))
	assert.Equal(t, `package breed_service

type BreedCreateRequest struct {
	Name string `+"`json:\"name\"`"+`
}
`, readFile(t, filepath.Join(folder, "request.go")))
	assert.Equal(t, `package breed_service

type KindResponse struct {
	Title string `+"`json:\"title\"`"+`
}

type BreedResponse struct {
	Id   int          `+"`json:\"id\"`"+`
	Kind KindResponse `+"`json:\"kind\"`"+`
}
`, readFile(t, filepath.Join(folder, "response.go")))
	assert.NotContains(t, readFile(t, filepath.Join(folder, "di.go")), "maker:source")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/.env")), "\nBREED_SERVICE_URL=http://localhost:9000\n")

	c := breedClient(a)
	for key, want := range map[string]any{
		"saved_name": "breed-service", "source": "", "source_id": nil, "url": "http://localhost:9000", "timeout_ms": 10000.0,
		"retries": 0.0, "stale": []any{}, "draft": false, "errors": []any{},
	} {
		assert.Equal(t, want, c[key], key)
	}
	m := clientMethod(a, "breed_create")
	for key, want := range map[string]any{
		"path": "/v1/breed", "full_path": "/v1/breed", "timeout_ms": 500.0, "retries": 2.0, "source_id": nil, "draft": false, "errors": []any{},
		"request_id": clientDto(a, "requests", "breed_create")["id"], "response_id": clientDto(a, "responses", "breed")["id"],
	} {
		assert.Equal(t, want, m[key], key)
	}
	if !testing.Short() {
		goServiceBuild(t, filepath.Join(dir, "shop"))
	}

	before := stableTree(breedClient(a))
	reload(a)
	assert.Equal(t, before, stableTree(breedClient(a)))
}

func fieldErrorNames(out map[string]any) []string {
	names := []string{}
	for _, e := range list(out["errors"]) {
		names = append(names, e["name"].(string))
	}
	return names
}

// Раздел API сервиса и клиент — разные области: имена Dto не мешают друг другу, чужой Dto выбрать нельзя.
func TestManualClientIsOwnArea(t *testing.T) {
	a, dir, _ := manualClient(t)
	own := newDto(a, apiFile(a, "responses", "item")["id"].(string), "breed")
	shop := service(a, "shop")
	assert.Len(t, list(list(shop["responses"])[0]["dtos"]), 1, "Dto клиента в разделе сервиса нет")
	c, written := breedClient(a), snapshot(t, dir)
	foreign := clientDto(a, "responses", "kind")["id"]
	itemCtl := list(shop["controllers"])[0]["id"].(string)

	for _, tc := range []struct {
		path  string
		body  map[string]any
		field string
	}{
		{"/api/endpoint/controller/" + c["id"].(string), map[string]any{"name": "x", "method": "GET", "response_id": own}, "response_id"},
		{"/api/endpoint/controller/" + itemCtl, map[string]any{"name": "x", "method": "GET", "response_id": foreign}, "response_id"},
		{"/api/field/dto/" + foreign.(string), map[string]any{"name": "x", "type": "object", "dto_id": own}, "dto_id"},
		{"/api/field/dto/" + own, map[string]any{"name": "x", "type": "object", "dto_id": foreign}, "dto_id"},
		{"/api/field/dto/" + foreign.(string), map[string]any{"name": "x", "type": "object", "dto_id": foreign}, "dto_id"},
		{"/api/dto/file/" + clientFile(c, "responses"), map[string]any{"name": "breed"}, "name"},
		{"/api/endpoint/controller/" + c["id"].(string), map[string]any{"name": "breed_create", "method": "GET"}, "name"},
	} {
		tc.body["id"] = uuid.New().String()
		code, out := a.do("POST", tc.path, tc.body)
		assert.Equal(t, http.StatusBadRequest, code, "%s %v", tc.path, tc.body)
		assert.Equal(t, []string{tc.field}, fieldErrorNames(out), "%s %v", tc.path, tc.body)
	}
	assert.Equal(t, written, snapshot(t, dir))

	// фабрик и файлов TS у клиента нет, таймаута у endpoint контроллера — тоже
	newDto(a, clientFile(c, "responses"), "new_breed")
	newDto(a, clientFile(c, "requests"), "sources")
	newNode(a, "/api/endpoint/controller/"+itemCtl, map[string]any{"name": "get", "method": "GET", "response_id": own, "timeout_ms": 5, "retries": 1})
	e := list(list(service(a, "shop")["controllers"])[0]["endpoints"])[0]
	assert.Equal(t, []any{nil, nil}, []any{e["timeout_ms"], e["retries"]})
	newNode(a, "/api/endpoint/controller/"+c["id"].(string), map[string]any{"name": "get_2", "method": "GET", "path": "/2"})
	assert.Equal(t, "get2", clientMethod(a, "get2")["name"])
	code, _ := a.do("POST", "/api/endpoint/controller/"+c["id"].(string), map[string]any{"id": uuid.New().String(), "name": "get2", "method": "GET"})
	assert.Equal(t, http.StatusBadRequest, code, "get_2 и get2 — один метод Go")
	if !testing.Short() {
		goServiceBuild(t, filepath.Join(dir, "shop"))
	}
}

// Черновик клиента: его Dto, поля и методы ждут записи клиента, переживают перечитывание и пишутся вместе с ним.
func TestManualClientDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId, _ := newShop(t, a)
	written := snapshot(t, dir)
	id, dto, inner := uuid.New().String(), uuid.New().String(), uuid.New().String()
	out := a.ok("POST", "/api/client/service/"+serviceId, map[string]any{"id": id, "name": "", "url": "", "draft": true})
	assert.Equal(t, []string{"name"}, fieldErrorNames(out))
	c := list(service(a, "shop")["clients"])[0]
	assert.Equal(t, []any{true, "", ""}, []any{c["draft"], c["source"], c["saved_name"]})
	require.Len(t, c["requests"], 1)
	require.Len(t, c["responses"], 1)
	file := clientFile(c, "responses")
	assert.Equal(t, "response", list(c["responses"])[0]["name"])

	post := func(path string, body map[string]any) { t.Helper(); a.ok("POST", path, body) }
	post("/api/dto/file/"+file, map[string]any{"id": inner, "name": "kind", "draft": false})
	post("/api/dto/file/"+file, map[string]any{"id": dto, "name": "breed", "draft": true})
	post("/api/field/dto/"+dto, map[string]any{"id": uuid.New().String(), "name": "kind", "type": "object", "dto_id": inner, "draft": true})
	post("/api/endpoint/controller/"+id, map[string]any{"id": uuid.New().String(), "name": "breed_get", "method": "GET", "path": "/breed", "response_id": dto, "retries": 1, "draft": false})
	code, out := a.do("POST", "/api/dto/file/"+file, map[string]any{"id": uuid.New().String(), "name": "breed"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{"name"}, fieldErrorNames(out))
	assert.Equal(t, written, snapshot(t, dir))

	reload(a)
	c = list(service(a, "shop")["clients"])[0]
	m := list(c["endpoints"])[0]
	assert.Equal(t, []any{"/breed", true, 1.0, dto}, []any{m["full_path"], m["draft"], m["retries"], m["response_id"]})

	assert.Equal(t, noLinks, a.ok("PUT", "/api/client/"+c["id"].(string), clientBody(c, map[string]any{"name": "breed-service", "url": "http://breeds"})))
	c = breedClient(a)
	assert.Equal(t, file, clientFile(c, "responses"), "раздел остаётся тем же узлом")
	assert.Equal(t, []any{false, false}, []any{c["draft"], clientMethod(a, "breed_get")["draft"]})
	assert.Len(t, c["responses"], 1)
	folder := filepath.Join(dir, "shop/client/breed-service")
	assert.Contains(t, readFile(t, filepath.Join(folder, "client.go")), "BreedGet(ctx context.Context, req http.Empty) (*BreedResponse, error)")
	assert.Contains(t, readFile(t, filepath.Join(folder, "response.go")), "Kind KindResponse")
	if !testing.Short() {
		goServiceBuild(t, filepath.Join(dir, "shop"))
	}

	// черновики записанного клиента находят его после перечитывания
	name := uuid.New().String()
	a.ok("POST", "/api/dto/file/"+clientFile(c, "requests"), map[string]any{"id": name, "name": "", "draft": true})
	a.ok("POST", "/api/endpoint/controller/"+c["id"].(string), map[string]any{"id": uuid.New().String(), "name": "breed_add", "method": "POST", "request_id": name, "draft": true})
	reload(a)
	assert.Equal(t, clientDto(a, "requests", "")["id"], clientMethod(a, "breed_add")["request_id"])
	a.ok("PUT", "/api/dto/"+name, map[string]any{"name": "breed_add", "file_id": clientFile(breedClient(a), "requests")})
	assert.Equal(t, false, clientMethod(a, "breed_add")["draft"])

	// удалённый клиент уносит свои черновики
	a.ok("POST", "/api/dto/file/"+clientFile(breedClient(a), "requests"), map[string]any{"id": uuid.New().String(), "name": "", "draft": true})
	a.ok("DELETE", "/api/client/"+breedClient(a)["id"].(string), nil)
	assert.Empty(t, service(a, "shop")["clients"])
	assert.Equal(t, written, snapshot(t, dir))
}

// В черновике клиента те же связи: новый Dto выбирается у метода и следует за его именем.
func TestManualClientDraftLinks(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId, _ := newShop(t, a)
	written := snapshot(t, dir)
	id, method := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/client/service/"+serviceId, map[string]any{"id": id, "name": "", "url": "http://breeds", "draft": true})
	a.ok("POST", "/api/endpoint/controller/"+id, map[string]any{"id": method, "name": "breed_get", "method": "GET"})
	client := func() map[string]any { return list(service(a, "shop")["clients"])[0] }
	dto := uuid.New().String()
	a.ok("POST", "/api/dto/endpoint/"+method, map[string]any{"id": dto, "section": "response", "name": "breed_get", "file_id": clientFile(client(), "responses")})
	m := list(client()["endpoints"])[0]
	assert.Equal(t, dto, m["response_id"])

	row := linkedRows(t, a.ok("PUT", "/api/endpoint/"+method, methodBody(m, map[string]any{"name": "dog_get"})))["response / breed_get"]
	assert.Equal(t, []any{"shop", "dog_get", true}, []any{row["service"], row["new_name"], row["draft"]})
	code, out := putLinked(a, "/api/endpoint/"+method, methodBody(m, map[string]any{"name": "dog_get"}), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	c := client()
	assert.Equal(t, "dog_get", list(c["endpoints"])[0]["name"])
	assert.Equal(t, "dog_get", list(list(c["responses"])[0]["dtos"])[0]["name"])
	removed := a.ok("DELETE", "/api/dto/"+dto, map[string]any{"preview": true})["linked"].(map[string]any)
	assert.Len(t, removed["endpoints"], 1)

	assert.Equal(t, written, snapshot(t, dir))
	a.ok("DELETE", "/api/client/"+id, nil)
	assert.Empty(t, service(a, "shop")["clients"])
}

// Клиент черновика сервиса со всем содержимым пишется вместе с сервисом.
func TestManualClientUnderServiceDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	svc, id := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": svc, "name": "", "draft": true})
	a.ok("POST", "/api/client/service/"+svc, map[string]any{"id": id, "name": "breed-service", "url": "http://breeds"})
	c := list(services(a)[0]["clients"])[0]
	a.ok("POST", "/api/dto/file/"+clientFile(c, "requests"), map[string]any{"id": uuid.New().String(), "name": "breed"})
	a.ok("POST", "/api/endpoint/controller/"+id, map[string]any{"id": uuid.New().String(), "name": "breed_get", "method": "GET"})
	a.ok("PUT", "/api/service/"+svc, map[string]any{"name": "shop"})
	assert.Equal(t, false, breedClient(a)["draft"])
	assert.Equal(t, false, clientMethod(a, "breed_get")["draft"])
	assert.Equal(t, false, clientDto(a, "requests", "breed")["draft"])
}

// Переименование и удаление: Dto меняет поля и методы клиента, метод — свои Dto с автоименем; одноимённый Dto
// сервиса не тронут.
func TestManualClientRenameAndDelete(t *testing.T) {
	a, dir, _ := manualClient(t)
	own := newDto(a, apiFile(a, "responses", "item")["id"].(string), "kind")
	newField(a, own, map[string]any{"name": "id", "type": "int"})
	itemFile := readFile(t, filepath.Join(dir, "shop/api/response/item.go"))
	folder := filepath.Join(dir, "shop/client/breed-service")
	file := func(name string) string { return readFile(t, filepath.Join(folder, name)) }

	dtoBody := func(section, name, to string) (string, map[string]any) {
		d := clientDto(a, section, name)
		return "/api/dto/" + d["id"].(string), map[string]any{"name": to, "file_id": clientFile(breedClient(a), section)}
	}
	path, body := dtoBody("responses", "breed", "dog")
	assert.Equal(t, noLinks, a.ok("PUT", path, body))
	assert.Contains(t, file("client.go"), "(*DogResponse, error)")
	assert.Contains(t, file("client.go"), "http.Call[DogResponse]")
	path, body = dtoBody("responses", "kind", "type")
	assert.Equal(t, noLinks, a.ok("PUT", path, body))
	assert.Contains(t, file("response.go"), "Kind TypeResponse")
	path, body = dtoBody("responses", "type", "type")
	body["file_id"] = clientFile(breedClient(a), "requests")
	code, out := a.do("PUT", path, body)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{"file_id"}, fieldErrorNames(out))

	m := clientMethod(a, "breed_create")
	rename := "/api/endpoint/" + m["id"].(string)
	linked := a.ok("PUT", rename, methodBody(m, map[string]any{"name": "dog_create"}))
	rows := linkedRows(t, linked)
	require.Contains(t, rows, "request / breed_create")
	assert.Equal(t, []any{"shop", "dog_create"}, []any{rows["request / breed_create"]["service"], rows["request / breed_create"]["new_name"]})
	code, out = putLinked(a, rename, methodBody(m, map[string]any{"name": "dog_create"}), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Contains(t, file("client.go"), "DogCreate(ctx context.Context, req DogCreateRequest)")
	assert.Contains(t, file("client.go"), `"/v1/breed"`)
	assert.Contains(t, file("request.go"), "type DogCreateRequest struct")

	remove := func(section, name string) map[string]any {
		t.Helper()
		path := "/api/dto/" + clientDto(a, section, name)["id"].(string)
		first := a.ok("DELETE", path, map[string]any{"preview": true})
		choices := []map[string]any{}
		for _, l := range linkedRows(t, first) {
			choices = append(choices, map[string]any{"id": l["id"], "action": l["default"]})
		}
		a.ok("DELETE", path, map[string]any{"version": first["linked"].(map[string]any)["version"], "choices": choices})
		return first["linked"].(map[string]any)
	}
	removed := remove("responses", "dog")
	assert.Equal(t, "breed-service / dog_create", list(removed["endpoints"])[0]["text"])
	assert.Empty(t, removed["manual"])
	assert.Contains(t, file("client.go"), "(*http.Empty, error)")
	assert.NotContains(t, file("response.go"), "DogResponse")

	owner := newDto(a, clientFile(breedClient(a), "responses"), "owner")
	field := newField(a, owner, map[string]any{"name": "type", "type": "object", "dto_id": clientDto(a, "responses", "type")["id"]})
	assert.Equal(t, "response / owner / type", list(remove("responses", "type")["links"])[0]["text"])
	assert.Contains(t, file("response.go"), "Type string")
	a.ok("DELETE", "/api/field/"+field, nil)
	a.ok("DELETE", "/api/field/"+list(clientDto(a, "requests", "dog_create")["fields"])[0]["id"].(string), nil)
	assert.Contains(t, file("request.go"), "type DogCreateRequest struct {\n}")
	assert.Contains(t, file("response.go"), "type OwnerResponse struct {\n}")
	assert.Equal(t, itemFile, readFile(t, filepath.Join(dir, "shop/api/response/item.go")))
	if !testing.Short() {
		goServiceBuild(t, filepath.Join(dir, "shop"))
	}

	code, _ = a.do("DELETE", rename, nil)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, breedClient(a)["endpoints"])
	assert.NotContains(t, file("client.go"), "DogCreate")
}

// Новый Dto метода: имя по умолчанию — имя метода, файл — единственный файл раздела; другого файла у
// клиента не бывает.
func TestManualClientMethodDto(t *testing.T) {
	a, dir, _ := manualClient(t)
	c := breedClient(a)
	get := newNode(a, "/api/endpoint/controller/"+c["id"].(string), map[string]any{"name": "breed_get", "method": "GET", "path": "/breed/:id"})
	autoName := func(id any, section string) any {
		return a.ok("POST", "/api/dto/name", map[string]any{"endpoint_id": id, "section": section})["name"]
	}
	assert.Equal(t, "breed_get", autoName(get, "request"))
	assert.Equal(t, "breed_create2", autoName(clientMethod(a, "breed_create")["id"], "request"))

	body := map[string]any{"id": uuid.New().String(), "section": "response", "name": "breed_get", "file_id": uuid.New().String(), "file_name": "other"}
	written := snapshot(t, dir)
	code, out := a.do("POST", "/api/dto/endpoint/"+get, body)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []string{"file_id"}, fieldErrorNames(out))
	for _, r := range []struct{ method, path string }{
		{"PUT", "/api/dto-file/" + clientFile(c, "responses")},
		{"DELETE", "/api/dto-file/" + clientFile(c, "responses")},
		{"POST", "/api/dto-file/service/" + c["id"].(string)},
		{"POST", "/api/client/" + c["id"].(string) + "/refresh"},
	} {
		code, _ := a.do(r.method, r.path, map[string]any{"id": uuid.New().String(), "name": "other", "section": "response"})
		assert.Contains(t, []int{http.StatusBadRequest, http.StatusNotFound}, code, r.path)
	}
	assert.Equal(t, written, snapshot(t, dir))

	body["file_id"], body["file_name"] = clientFile(c, "responses"), ""
	a.ok("POST", "/api/dto/endpoint/"+get, body)
	m := clientMethod(a, "breed_get")
	assert.Equal(t, []any{body["id"], false}, []any{m["response_id"], m["draft"]})
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/client/breed-service/client.go")), "(*BreedGetResponse, error)")

	// ошибка метода ждёт в черновике
	out = a.ok("PUT", "/api/endpoint/"+get, methodBody(m, map[string]any{"path": "/breed/one", "timeout_ms": 0}))
	assert.Equal(t, []string{"timeout_ms"}, fieldErrorNames(out))
	m = clientMethod(a, "breed_get")
	assert.Equal(t, []any{true, "/breed/one"}, []any{m["draft"], m["full_path"]})
	a.ok("PUT", "/api/endpoint/"+get, methodBody(m, map[string]any{"timeout_ms": 70, "retries": 0}))
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/client/breed-service/client.go")), `"/breed/one", req, http.Timeout(70*time.Millisecond), http.Retries(0))`)
}

// У ручного клиента обязателен адрес, остальные правила имени — общие.
func TestManualClientCreateErrors(t *testing.T) {
	a, dir, serviceId := manualClient(t)
	written := snapshot(t, dir)
	for field, body := range map[string]map[string]any{
		"url":  {"name": "dogs", "url": ""},
		"name": {"name": "breed-service", "url": "http://x"},
	} {
		body["id"] = uuid.New().String()
		code, out := a.do("POST", "/api/client/service/"+serviceId, body)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, []string{field}, fieldErrorNames(out))
	}
	assert.Equal(t, written, snapshot(t, dir))
	assert.Len(t, service(a, "shop")["clients"], 1)
}
