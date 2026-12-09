package controller_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// attributeNamed — колонка таблицы по имени из GET /api/tree (перечитывание меняет id сервисов).
func attributeNamed(a *api, entity, nameDb string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] != entity {
				continue
			}
			for _, attr := range list(e["attributes"]) {
				if attr["name_db"] == nameDb {
					return attr
				}
			}
		}
	}
	a.t.Fatalf("column %s.%s not found in tree", entity, nameDb)
	return nil
}

// Новая таблица сразу имеет колонку id serial primary key; смена типа на uuid ставит default.
func TestNewTableHasIdColumn(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	file := filepath.Join(dir, "shop/entity/product.go")
	id := attributeNamed(a, "product", "id")
	assert.Equal(t, "int", id["type"])
	assert.Equal(t, true, id["primary_key"])
	assert.Contains(t, readFile(t, file), "maker:type_db=serial")

	attrId := id["id"].(string)
	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	id = attributeNamed(a, "product", "id")
	assert.Equal(t, "uuid", id["type"])
	assert.Equal(t, "gen_random_uuid()", id["default"])
	assert.Contains(t, readFile(t, file), "maker:type_db=uuid,default=gen_random_uuid()")
	assert.Contains(t, readFile(t, file), "uuid.UUID")

	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "id", "type": "int", "primary_key": true})
	id = attributeNamed(a, "product", "id")
	assert.Equal(t, "", id["default"], "возврат на int сбрасывает default")
	assert.Contains(t, readFile(t, file), "maker:type_db=serial\n")
}

// Длина только у string (по умолчанию 255); неизвестный type_db в файле — ошибка колонки, не 500.
func TestColumnLengthAndUnknownType(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	code, _ := a.do("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "count", "type": "int", "length": 10})
	assert.Equal(t, http.StatusBadRequest, code, "длина только у string")

	titleId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": titleId, "name_db": "title", "type": "string", "length": 64})
	file := filepath.Join(dir, "shop/entity/product.go")
	assert.Contains(t, readFile(t, file), "maker:type_db=varchar(64)")

	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "note", "type": "string"})
	assert.Contains(t, readFile(t, file), "maker:type_db=varchar(255)")

	src := strings.Replace(readFile(t, file), "maker:type_db=varchar(64)", "maker:type_db=bigint", 1)
	require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
	// правка на диске: первый запрос получает 409 и перечитывает файлы
	code, _ = a.do("PUT", "/api/attribute/"+titleId, map[string]any{"name_db": "title", "type": "string", "length": 64})
	assert.Equal(t, http.StatusConflict, code)

	title := attributeNamed(a, "product", "title")
	assert.Equal(t, "unknown type 'bigint'", title["error"])
	assert.Equal(t, "", title["type"])
}

// Ключ и колонки с default, у которых нулевое значение Go не бывает настоящим (uuid, время),
// получают nullzero: bun вставляет DEFAULT вместо нулевого значения (FAQ 9). У bool/int/string
// с default тега нет: false, 0 и "" пишутся как есть.
func TestColumnNullZeroTag(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "created_at", "type": "datetime", "default": "now()"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "title", "type": "string"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "active", "type": "bool", "default": "true"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "count", "type": "int", "default": "5"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "token", "type": "uuid", "default": "gen_random_uuid()"})

	src := readFile(t, filepath.Join(dir, "shop/entity/product.go"))
	assert.Contains(t, src, `bun:"id,pk,nullzero"`)
	assert.Contains(t, src, `bun:"created_at,nullzero"`)
	assert.Contains(t, src, `bun:"title"`)
	assert.Contains(t, src, `bun:"active"`, "false с default true пишется как есть")
	assert.Contains(t, src, `bun:"count"`)
	assert.Contains(t, src, `bun:"token,nullzero"`)

	// файл перечитывается, тег сохраняется при правке
	a.ok("POST", "/api/service/reload", nil)
	title := attributeNamed(a, "product", "title")
	a.ok("PUT", "/api/attribute/"+title["id"].(string), map[string]any{"name_db": "title", "type": "string", "default": "''"})
	src = readFile(t, filepath.Join(dir, "shop/entity/product.go"))
	assert.Contains(t, src, `bun:"id,pk,nullzero"`)
	assert.Contains(t, src, `bun:"title"`, "string с default — без nullzero")

	// файлы без nullzero (до этой правки шаблона) читаются как прежде
	old := strings.ReplaceAll(src, ",nullzero", "")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop/entity/product.go"), []byte(old), 0o644))
	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, true, attributeNamed(a, "product", "id")["primary_key"])
	assert.Equal(t, "''", attributeNamed(a, "product", "title")["default"])
}
