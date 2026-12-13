package controller_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Незаписанный контроллер с черновиком endpoint: удаление контроллера убирает оба из дерева.
func TestDeleteUnwrittenControllerWithEndpointDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	ctlId := uuid.New().String()
	epId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"draft": true, "id": ctlId, "name": ""})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "archive", "method": "POST", "path": "/archive"})

	a.ok("DELETE", "/api/controller/"+ctlId, nil)

	require.Len(t, services(a), 1)
	assert.Empty(t, services(a)[0]["controllers"])
	code, _ := a.do("DELETE", "/api/endpoint/"+epId, nil)
	assert.Equal(t, http.StatusNotFound, code)
}

// Незаписанный сервис с черновиком контроллера: удаление сервиса убирает и черновик контроллера.
func TestDeleteUnwrittenServiceWithControllerDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"draft": true, "id": sid, "name": ""})
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"draft": true, "id": uuid.New().String(), "name": ""})

	a.ok("DELETE", "/api/service/"+sid, nil)

	assert.Empty(t, services(a))
}

// Записанный endpoint с черновиком поверх: удаление убирает оба.
func TestDeleteWrittenEndpointWithDraftOver(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	ctlId := uuid.New().String()
	epId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"id": ctlId, "name": "item"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "archive", "method": "POST", "path": "/archive"})
	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "", "method": "POST", "path": "/archive"})

	a.ok("DELETE", "/api/endpoint/"+epId, nil)

	code, _ := a.do("DELETE", "/api/endpoint/"+epId, nil)
	assert.Equal(t, http.StatusNotFound, code)
	assert.Empty(t, list(controllerNode(a, ctlId)["endpoints"]))
}
