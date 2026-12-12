package controller_test

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// newServiceWithEndpoint — сервис shop: контроллер item с endpoint archive и типом DTO, таблица product.
func newServiceWithEndpoint(t *testing.T, a *api) string {
	sid := uuid.New().String()
	ctlId := uuid.New().String()
	epId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"id": ctlId, "name": "item"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "archive", "method": "POST", "path": "/archive"})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "request", "name": "query", "type": "string"})
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"draft": true, "id": uuid.New().String(), "name": "tag"})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": "product"})
	return sid
}

// assertServiceDeleted — сервиса нет ни в дереве, ни на диске.
func assertServiceDeleted(t *testing.T, a *api, dir string) {
	assert.Empty(t, services(a))
	assert.NoDirExists(t, filepath.Join(dir, "shop"))
}

func TestDeleteServiceWithEndpoint(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := newServiceWithEndpoint(t, a)
	a.ok("DELETE", "/api/service/"+sid, nil)
	assertServiceDeleted(t, a, dir)
}

// Сервис прочитан с диска: при удалении движок дочитывает файлы endpoint внутри папки
// контроллера, они разбираются через контроллер, а не на уровне сервиса.
func TestDeleteServiceWithEndpointAfterReload(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	newServiceWithEndpoint(t, a)
	a.ok("POST", "/api/service/reload", nil)
	a.ok("DELETE", "/api/service/"+serviceId(t, a, "shop"), nil)
	assertServiceDeleted(t, a, dir)
}

func TestDeleteServiceWithEndpointNewProcess(t *testing.T) {
	dir := t.TempDir()
	newServiceWithEndpoint(t, newAPI(t, dir))
	a := newAPI(t, dir)
	a.ok("DELETE", "/api/service/"+serviceId(t, a, "shop"), nil)
	assertServiceDeleted(t, a, dir)
}

// serviceId — id сервиса по имени из дерева.
func serviceId(t *testing.T, a *api, name string) string {
	for _, s := range services(a) {
		if s["name"] == name {
			return s["id"].(string)
		}
	}
	t.Fatalf("нет сервиса %s", name)
	return ""
}

// Пустое имя остаётся черновиком: saved_name — имя на диске, удаляется записанный сервис.
func TestDeleteServiceWithEmptyNameDraft(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := newServiceWithEndpoint(t, a)
	a.ok("PUT", "/api/service/"+sid, map[string]any{"name": ""})
	assert.Equal(t, "", services(a)[0]["name"])
	assert.Equal(t, "shop", services(a)[0]["saved_name"])
	a.ok("DELETE", "/api/service/"+sid, nil)
	assertServiceDeleted(t, a, dir)
}
