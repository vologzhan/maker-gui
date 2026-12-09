package controller_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Миграция сервиса в тесте: в сервисе shop создаётся таблица, её правка — текущая миграция.
func newServiceWithMigration(t *testing.T, dir string, makefile string) (*api, string) {
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": "product"})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop", "Makefile"), []byte(makefile), 0o644))
	return a, sid
}

// Ошибка make — 422 с выводом, текущая миграция не зафиксирована (FAQ 23–24).
func TestMigrateUpFailureKeepsMigration(t *testing.T) {
	dir := t.TempDir()
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@echo 'relation does not exist'\n\t@exit 1\n")
	require.NotNil(t, services(a)[0]["migration"])

	code, out := a.do("POST", "/api/service/"+sid+"/migrate", nil)
	assert.Equal(t, 422, code, "%v", out)
	assert.Contains(t, out["message"], "relation does not exist")
	assert.NotNil(t, services(a)[0]["migration"], "миграция осталась незафиксированной")
}

// Успешный make — 200, текущая миграция зафиксирована (migration null) (FAQ 23, 27).
func TestMigrateUpSuccessCommitsMigration(t *testing.T) {
	dir := t.TempDir()
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@echo applied\n")
	require.NotNil(t, services(a)[0]["migration"])

	a.ok("POST", "/api/service/"+sid+"/migrate", nil)
	assert.Nil(t, services(a)[0]["migration"])
}
