package controller_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Клиентов у нового сервиса нет, но раздел есть; endpoint контроллера без настроек.
func TestTreeClientFieldsEmpty(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId, itemId := newShop(t, a)
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+itemId, map[string]any{"id": epId, "name": "get", "method": "GET", "path": "/get"})

	svc := serviceNode(a, serviceId)
	assert.Equal(t, true, svc["has_clients"])
	assert.Equal(t, []any{}, svc["clients"])

	ep := list(controllerNode(a, itemId)["endpoints"])[0]
	assert.Nil(t, ep["source_id"])
	assert.Nil(t, ep["timeout_ms"])
	assert.Nil(t, ep["retries"])
}

// Удаление endpoint отвечает 200 с телом: linked — null, когда выбирать нечего.
func TestDeleteEndpointAnswersLinked(t *testing.T) {
	a := newAPI(t, t.TempDir())
	_, itemId := newShop(t, a)
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+itemId, map[string]any{"id": epId, "name": "get", "method": "GET", "path": "/get"})

	code, out := a.do("DELETE", "/api/endpoint/"+epId, nil)
	require.Equal(t, http.StatusOK, code)
	assert.Contains(t, out, "linked")
	assert.Nil(t, out["linked"])
}

// maker-gui получает контроллер client с пятью endpoint: их маршруты и DTO пишет maker.
func TestSelfClientController(t *testing.T) {
	a := newSelfAPI(t)
	var client map[string]any
	for _, c := range list(services(a)[0]["controllers"]) {
		if c["name"] == "client" {
			client = c
		}
	}
	require.NotNil(t, client)
	assert.Equal(t, "/api/client", client["path"])

	routes := map[string]string{}
	for _, e := range list(client["endpoints"]) {
		routes[e["name"].(string)] = e["method"].(string) + " " + e["full_path"].(string)
	}
	assert.Equal(t, map[string]string{
		"create":    "POST /api/client/service/:service_id",
		"update":    "PUT /api/client/:id",
		"selection": "PUT /api/client/:id/selection",
		"refresh":   "POST /api/client/:id/refresh",
		"delete":    "DELETE /api/client/:id",
	}, routes)
}
