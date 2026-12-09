package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Переименование сервиса go меняет папку и вставки имени: module в go.mod и импорты.
// Занятое имя — 409. Удаление — папка целиком.
func TestRenameAndDeleteService(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	shopId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": shopId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+shopId, map[string]any{"id": entityId, "name": "product"})

	otherId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": otherId, "name": "other"})

	code, out := a.do("PUT", "/api/service/"+otherId, map[string]any{"name": "shop"})
	assert.Equal(t, http.StatusConflict, code, "%v", out)

	a.ok("PUT", "/api/service/"+shopId, map[string]any{"name": "store"})

	assert.DirExists(t, filepath.Join(dir, "store-service"))
	assert.NoDirExists(t, filepath.Join(dir, "shop-service"))
	assert.Contains(t, readFile(t, filepath.Join(dir, "store-service/http/go.mod")), "module store-service")
	assert.Contains(t, readFile(t, findFileWith(t, dir, "bun.BaseModel")), `"store-service/shared/dto"`)

	svcs := services(a)
	require.Len(t, svcs, 2)

	a.ok("DELETE", "/api/service/"+shopId, nil)
	assert.NoDirExists(t, filepath.Join(dir, "store-service"))
	svcs = services(a)
	require.Len(t, svcs, 1)
	assert.Equal(t, "other", svcs[0]["name"])
}

// Сервис набора maker (Only) нельзя создать, переименовать и удалить (FAQ 18).
func TestFixedServiceIsNotChangeable(t *testing.T) {
	a := newSelfAPI(t)

	sid := services(a)[0]["id"].(string)

	code, _ := a.do("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "x", "template": "maker"})
	assert.Equal(t, http.StatusForbidden, code)

	code, _ = a.do("PUT", "/api/service/"+sid, map[string]any{"name": "x"})
	assert.Equal(t, http.StatusForbidden, code)

	code, _ = a.do("DELETE", "/api/service/"+sid, nil)
	assert.Equal(t, http.StatusForbidden, code)
}
