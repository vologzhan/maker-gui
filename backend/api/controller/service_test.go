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
// Занятое имя — черновик (FAQ 2). Удаление — папка целиком.
func TestRenameAndDeleteService(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	shopId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": shopId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+shopId, map[string]any{"id": entityId, "name": "product"})

	otherId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": otherId, "name": "other"})

	out := a.ok("PUT", "/api/service/"+otherId, map[string]any{"name": "shop"})
	assert.Equal(t, []any{map[string]any{"name": "name", "message": "service 'shop' already exists", "confirm": false}}, out["errors"])
	assert.DirExists(t, filepath.Join(dir, "other"))

	// имя освободилось — черновик other записывается каскадом (FAQ 7)
	a.ok("PUT", "/api/service/"+shopId, map[string]any{"name": "store"})

	assert.DirExists(t, filepath.Join(dir, "store"))
	assert.DirExists(t, filepath.Join(dir, "shop"))
	assert.NoDirExists(t, filepath.Join(dir, "other"))
	assert.Contains(t, readFile(t, filepath.Join(dir, "store/go.mod")), "module github.com/vologzhan/store\n")
	assert.FileExists(t, filepath.Join(dir, "store/entity/product.go"))

	svcs := services(a)
	require.Len(t, svcs, 2)

	a.ok("DELETE", "/api/service/"+shopId, nil)
	assert.NoDirExists(t, filepath.Join(dir, "store"))
	svcs = services(a)
	require.Len(t, svcs, 1)
	assert.Equal(t, "shop", svcs[0]["name"])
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

// Смена шаблона записанного сервиса — заглушка: 400 с ошибкой поля template, запрос отклоняется целиком.
func TestServiceTemplateIsNotChangeable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	id := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": id, "name": "shop", "template": "go"})

	code, out := a.do("PUT", "/api/service/"+id, map[string]any{"name": "store", "template": "other"})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, []any{map[string]any{"name": "template", "message": "template editing not implemented"}}, out["errors"])
	assert.DirExists(t, filepath.Join(dir, "shop"))
	assert.NoDirExists(t, filepath.Join(dir, "store"))
	assert.Equal(t, "shop", services(a)[0]["name"])
	assert.Equal(t, false, services(a)[0]["draft"])

	a.ok("PUT", "/api/service/"+id, map[string]any{"name": "store", "template": "go"})
	assert.DirExists(t, filepath.Join(dir, "store"))
}
