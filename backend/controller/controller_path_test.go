package controller_test

import (
	"net/http"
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
