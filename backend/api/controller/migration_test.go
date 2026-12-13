package controller_test

import (
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// migrationFiles — имена файлов миграций сервиса по возрастанию.
func migrationFiles(t *testing.T, dir, service string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, service, "migrations", "*.sql"))
	require.NoError(t, err)
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = filepath.Base(f)
	}
	sort.Strings(names)
	return names
}

// Правки таблиц пишут одну текущую миграцию; пустая разница удаляет её файлы.
func TestMigrationWrittenOnTableChanges(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	assert.Empty(t, migrationFiles(t, dir, "shop"))
	assert.Nil(t, serviceNode(a, serviceId)["migration"])

	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	files := migrationFiles(t, dir, "shop")
	require.Len(t, files, 2)
	name := files[0][:len("20060102150405")]
	assert.Equal(t, []string{name + ".down.sql", name + ".up.sql"}, files)
	up := readFile(t, filepath.Join(dir, "shop/migrations", name+".up.sql"))
	assert.Contains(t, up, "CREATE TABLE product (id serial")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/migrations", name+".down.sql")), "DROP TABLE product;")

	m, ok := serviceNode(a, serviceId)["migration"].(map[string]any)
	require.True(t, ok, "migration в дереве")
	assert.Equal(t, name, m["name"])
	assert.Contains(t, m["up"], "CREATE TABLE product")
	assert.Contains(t, m["down"], "DROP TABLE product")

	// черновая колонка (без типа) в схему не входит
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "title"})
	assert.Equal(t, up, readFile(t, filepath.Join(dir, "shop/migrations", name+".up.sql")))

	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "goods"})
	assert.Equal(t, files, migrationFiles(t, dir, "shop"), "переименование перезаписывает те же файлы")
	up = readFile(t, filepath.Join(dir, "shop/migrations", name+".up.sql"))
	assert.Contains(t, up, "CREATE TABLE goods")
	assert.NotContains(t, up, "product")

	a.ok("DELETE", "/api/entity/"+entityId, nil)
	assert.Empty(t, migrationFiles(t, dir, "shop"), "пустая миграция удалена")
	assert.Nil(t, serviceNode(a, serviceId)["migration"])
}

// Перечитывание исходников забывает текущую миграцию: следующая правка пишет новый файл позже прежнего.
func TestMigrationForgottenOnReload(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "product"})
	first := migrationFiles(t, dir, "shop")
	require.Len(t, first, 2)

	a.ok("POST", "/api/service/reload", nil)
	assert.Nil(t, services(a)[0]["migration"])

	s := services(a)[0]
	entityId := list(s["entities"])[0]["id"].(string)
	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "goods"})

	files := migrationFiles(t, dir, "shop")
	require.Len(t, files, 4)
	assert.Equal(t, first, files[:2], "прежняя миграция не тронута")
	assert.Greater(t, files[2], first[1], "новая миграция позже прежней")
	second := readFile(t, filepath.Join(dir, "shop/migrations", files[3]))
	assert.Contains(t, second, "ALTER TABLE product RENAME TO goods")
}

// Записанную таблицу, на которую ссылаются, удалили (Unlink) и создали заново с тем же именем:
// в миграции DROP TABLE, затем CREATE TABLE.
func TestMigrationTableDeletedAndCreatedBack(t *testing.T) {
	dir := t.TempDir()
	userPost(t, dir)
	a := newAPI(t, dir)
	serviceId := services(a)[0]["id"].(string)

	code, out := deleteWith(a, entityIdNamed(a, "user"), map[string]string{"post.user_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})

	files := migrationFiles(t, dir, "shop")
	up := readFile(t, filepath.Join(dir, "shop/migrations", files[len(files)-1]))
	drop, create := strings.Index(up, `DROP TABLE "user"`), strings.Index(up, `CREATE TABLE "user"`)
	assert.GreaterOrEqual(t, drop, 0, up)
	assert.Greater(t, create, drop, up)
}
