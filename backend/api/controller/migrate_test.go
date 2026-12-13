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
	fakeDocker(t, "")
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
	fakeDocker(t, "")
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@echo applied\n")
	require.NotNil(t, services(a)[0]["migration"])

	a.ok("POST", "/api/service/"+sid+"/migrate", nil)
	assert.Nil(t, services(a)[0]["migration"])
}

// Docker не запущен — миграция поднимает его (`up -d --wait`) и останавливает после.
func TestMigrateUpStartsAndStopsDocker(t *testing.T) {
	dir := t.TempDir()
	calls := fakeDocker(t, "")
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@echo applied\n")

	a.ok("POST", "/api/service/"+sid+"/migrate", nil)
	log, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Equal(t, "compose ps --format {{.Name}}\t{{.Status}}\t{{.Ports}}\ncompose up -d --wait\ncompose down\n", string(log))
}

// Docker не запущен и миграция упала — docker всё равно останавливается.
func TestMigrateUpFailureStopsDocker(t *testing.T) {
	dir := t.TempDir()
	calls := fakeDocker(t, "")
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@exit 1\n")

	code, _ := a.do("POST", "/api/service/"+sid+"/migrate", nil)
	assert.Equal(t, 422, code)
	log, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Contains(t, string(log), "compose down\n")
}

// Docker уже запущен — миграция не запускает и не останавливает его.
func TestMigrateUpKeepsRunningDocker(t *testing.T) {
	dir := t.TempDir()
	calls := fakeDocker(t, `[ "$2" = ps ] && printf 'shop-db\tUp 5 seconds\t\n'`)
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@echo applied\n")

	a.ok("POST", "/api/service/"+sid+"/migrate", nil)
	log, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Equal(t, "compose ps --format {{.Name}}\t{{.Status}}\t{{.Ports}}\n", string(log))
}

// Ошибка `up` — 422 с выводом docker, make не запускается.
func TestMigrateUpDockerFailure(t *testing.T) {
	dir := t.TempDir()
	fakeDocker(t, `[ "$2" = up ] && { echo 'port is already allocated' >&2; exit 1; }; true`)
	a, sid := newServiceWithMigration(t, dir, "migrate-up:\n\t@echo applied\n")

	code, out := a.do("POST", "/api/service/"+sid+"/migrate", nil)
	assert.Equal(t, 422, code)
	assert.Contains(t, out["message"], "port is already allocated")
	assert.NotNil(t, services(a)[0]["migration"])
}
