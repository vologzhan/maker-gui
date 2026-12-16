package controller_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
	"github.com/vologzhan/maker/template"
)

// writeClient пишет сервису shop в папке dir клиента user-service: метод get с Request и Response.
func writeClient(t *testing.T, dir string) {
	t.Helper()
	tpl, err := template.New(os.DirFS("../../../templates"), "go")
	require.NoError(t, err)
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	svc, err := models.NewRoot(models.TemplateSet{Name: "go", Template: tpl, Node: node, SrcDir: dir}).ServiceNamed("shop")
	require.NoError(t, err)

	c, err := models.NewClient(svc, uuid.New(), models.ClientValues{Name: "user-service", Source: "user-service", ClientSettings: models.ClientSettings{Url: "http://localhost:8081", TimeoutMs: 700, Retries: 2}})
	require.NoError(t, err)
	v := models.EndpointValues{Name: "user_get", Method: "GET", Path: "/user/:id"}
	for section, id := range map[models.Section]*uuid.UUID{models.SectionRequest: &v.Request, models.SectionResponse: &v.Response} {
		files, err := c.DtoFiles(section)
		require.NoError(t, err)
		d, err := models.NewDto(files[0], uuid.New(), "user")
		require.NoError(t, err)
		field := models.FieldValues{Name: "id", Type: typeconv.FieldType{Name: "int"}}
		if section == models.SectionRequest {
			field.Sources = []string{typeconv.SourcePath}
		}
		_, err = models.NewField(d, uuid.New(), field)
		require.NoError(t, err)
		*id = d.Id()
	}
	timeout := 50
	v.TimeoutMs = &timeout
	_, err = models.NewClientEndpoint(c, uuid.New(), v)
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
}

// Дерево отдаёт прочитанных клиентов; значения, которых maker не разобрал, — ошибки узлов. В разделах
// API самого сервиса Dto клиента нет.
func TestTreeClients(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	newShop(t, a)
	writeClient(t, dir)
	a.ok("POST", "/api/service/reload", nil)

	svc := byName(t, services(a), "name", "shop")
	assert.Equal(t, true, svc["has_clients"])
	clients := list(svc["clients"])
	require.Len(t, clients, 1)
	c := clients[0]
	for key, want := range map[string]any{
		"name": "user-service", "saved_name": "user-service", "source": "user-service", "url": "http://localhost:8081",
		"timeout_ms": 700.0, "retries": 2.0, "draft": false, "errors": []any{}, "source_id": nil,
		"stale": []any{map[string]any{"kind": "service", "change": "removed", "text": "user-service"}},
	} {
		assert.Equal(t, want, c[key], key)
	}

	dtoIds := map[string]any{}
	for _, section := range []string{"request", "response"} {
		files := list(c[section+"s"])
		require.Len(t, files, 1)
		assert.Equal(t, section, files[0]["name"])
		dtos := list(files[0]["dtos"])
		require.Len(t, dtos, 1)
		assert.Equal(t, "user", dtos[0]["name"])
		dtoIds[section+"_id"] = dtos[0]["id"]
		field := list(dtos[0]["fields"])[0]
		assert.Equal(t, "id", field["name"])
		assert.Equal(t, "int", field["type"])
		assert.Equal(t, section == "request", field["from_path"])
	}
	endpoint := list(c["endpoints"])[0]
	for key, want := range map[string]any{
		"name": "user_get", "method": "GET", "full_path": "/user/:id", "timeout_ms": 50.0, "retries": nil,
		"request_id": dtoIds["request_id"], "response_id": dtoIds["response_id"], "errors": []any{},
	} {
		assert.Equal(t, want, endpoint[key], key)
	}

	replaceInFile(t, filepath.Join(dir, "shop/client/user-service/response.go"), "int", "Missing")
	replaceInFile(t, filepath.Join(dir, "shop/client/user-service/client.go"), "*UserResponse", "*GoneResponse")
	a.ok("POST", "/api/service/reload", nil)
	c = list(byName(t, services(a), "name", "shop")["clients"])[0]
	field := list(list(list(c["responses"])[0]["dtos"])[0]["fields"])[0]
	assert.Equal(t, "type", list(field["errors"])[0]["name"])
	assert.Equal(t, "response_id", list(list(c["endpoints"])[0]["errors"])[0]["name"])
}

// Раздел клиентов есть у нового сервиса и черновика, а у созданного раньше и у maker-gui — нет (№18, №35).
func TestTreeHasClients(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS("../../models/testdata/before-clients")))
	a := newAPI(t, dir)
	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "crm", "template": "go"})
	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "draft", "template": "go", "draft": true})

	got := map[any]any{}
	for _, s := range append(services(a), services(newSelfAPI(t))...) {
		got[s["name"]] = s["has_clients"]
	}
	assert.Equal(t, map[any]any{"shop": false, "crm": true, "draft": true, "maker-gui": false}, got)
}
