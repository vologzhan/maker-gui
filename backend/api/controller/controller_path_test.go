package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Путь контроллера задаётся при создании; пустой — путь по умолчанию от имени; неверный — 400.
func TestControllerCreateWithPath(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})

	withPath := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": withPath, "name": "user", "path": "/api/v2/user"})
	assert.Equal(t, "/api/v2/user", controllerNode(a, withPath)["path"])

	byName := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": byName, "name": "order", "path": ""})
	assert.Equal(t, "/api/order", controllerNode(a, byName)["path"])

	code, out := a.do("POST", "/api/controller/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "bad_path", "path": "bad"})
	assert.Equal(t, http.StatusBadRequest, code, "%v", out)
}

// Путь пустого контроллера хранится в di.go и переживает перечитывание; переменная g есть, только пока есть endpoint.
func TestControllerPathWithoutEndpoints(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop", "template": "go"})
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"id": uuid.New().String(), "name": "profile"})
	di := func() string { return readFile(t, filepath.Join(dir, "shop/api/controller/profile/di.go")) }
	reload := func() map[string]any {
		a.ok("POST", "/api/service/reload", nil)
		return list(services(a)[0]["controllers"])[0]
	}

	ctl := reload()
	a.ok("PUT", "/api/controller/"+ctl["id"].(string), map[string]any{"name": "profile", "path": "/api/path"})
	assert.Contains(t, di(), "\tserver.Group(\"/api/path\")\n")
	ctl = reload()
	assert.Equal(t, "/api/path", ctl["path"])

	for _, name := range []string{"get", "list"} {
		a.ok("POST", "/api/endpoint/controller/"+ctl["id"].(string), map[string]any{"id": uuid.New().String(), "name": name, "method": "GET", "path": "/" + name})
	}
	assert.Contains(t, di(), "\tg := server.Group(\"/api/path\")\n\n\thttp.Add(g, ")

	ctl = reload()
	eps := list(ctl["endpoints"])
	assert.Len(t, eps, 2)
	a.ok("DELETE", "/api/endpoint/"+eps[0]["id"].(string), nil)
	assert.Contains(t, di(), "\tg := server.Group(")
	a.ok("DELETE", "/api/endpoint/"+eps[1]["id"].(string), nil)
	assert.NotContains(t, di(), "g :=")
	assert.NotContains(t, di(), "util/http")
	assert.Equal(t, "/api/path", reload()["path"])
}
