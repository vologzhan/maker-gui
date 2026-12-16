package controller_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ekLinkTable — shop с таблицами post, tag и связкой post_tag (FK post_id, tag_id), в которой есть
// обычная колонка order_id — EK на order сервиса crm.
func ekLinkTable(t *testing.T, dir string) *api {
	t.Helper()
	a := newPlainPostTag(t, dir)
	crmId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": crmId, "name": "crm"})
	a.ok("POST", "/api/entity/service/"+crmId, map[string]any{"id": uuid.New().String(), "name": "order"})
	out := a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "order_id", "type": "ek", "ek_service": "crm", "ek_table": "order"})
	require.Equal(t, []string{}, errorsOf(out))

	return a
}

// Связующая колонка связки не может быть EK (FAQ 28), строка PK — тоже; обычная колонка связки — может.
func TestEkNotLinkNorPrimaryKey(t *testing.T) {
	dir := t.TempDir()
	a := ekLinkTable(t, dir)

	_, out := putPostTag(a, true, "post_id", "order_id")
	assert.NotEmpty(t, errorsOf(out), "EK не может быть связующей колонкой")
	assert.Equal(t, false, attributeNamed(a, "post_tag", "order_id")["link"])

	_, out = putPostTag(a, true, "post_id", "tag_id")
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
	assert.Equal(t, "ek", attributeNamed(a, "post_tag", "order_id")["type"], "EK остаётся обычной колонкой связки")
	assert.Equal(t, false, attributeNamed(a, "post_tag", "order_id")["link"])

	pk := attributeNamed(a, "post_tag", "id")
	out = a.ok("PUT", "/api/attribute/"+pk["id"].(string), map[string]any{"name_db": "id", "type": "ek", "ek_service": "crm", "ek_table": "order", "primary_key": true})
	assert.NotEmpty(t, errorsOf(out), "EK не может быть строкой PK")
	assert.Equal(t, "int", attributeNamed(a, "post_tag", "id")["saved_type"], "записано прежнее")
}

// Незаписанная колонка EK переживает перечитывание: цель хранится именами сервиса и таблицы.
func TestEkDraftSurvivesReload(t *testing.T) {
	dir := t.TempDir()
	a, orderId, _ := ekFixture(t, dir)
	a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "ek", "ek_service": "shop", "ek_table": "user"})

	a.ok("POST", "/api/service/reload", nil)
	draft := draftAttributeIn(t, a, "order")
	assert.Equal(t, "ek", draft["type"])
	assert.Equal(t, "shop", draft["ek_service"])
	assert.Equal(t, "user", draft["ek_table"])

	id := draft["id"].(string)
	out := a.ok("PUT", "/api/attribute/"+id, map[string]any{"name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user"})
	assert.Equal(t, []string{}, errorsOf(out))
	col := attributeNamed(a, "order", "user_id")
	assert.Equal(t, false, col["draft"])
	assert.Equal(t, "id", col["ek_column"])
}

// draftAttributeIn — незаписанная колонка таблицы name в дереве.
func draftAttributeIn(t *testing.T, a *api, name string) map[string]any {
	t.Helper()
	for _, attr := range list(entityNamed(a, name)["attributes"]) {
		if attr["draft"] == true {
			return attr
		}
	}
	require.FailNow(t, "нет черновика колонки в "+name)

	return nil
}

// Миграция: смена int на ek того же типа не создаёт файл; создание и удаление ek — создают.
func TestEkMigrationRules(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	shopId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": shopId, "name": "shop"})
	postId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+shopId, map[string]any{"id": postId, "name": "post"})
	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": uuid.New().String(), "name_db": "ref", "type": "int"})
	crmId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": crmId, "name": "crm"})
	a.ok("POST", "/api/entity/service/"+crmId, map[string]any{"id": uuid.New().String(), "name": "order"})
	a.ok("POST", "/api/service/reload", nil)
	postId = entityIdNamed(a, "post")

	before := migrationFiles(t, dir, "shop")
	ref := attributeNamed(a, "post", "ref")
	out := a.ok("PUT", "/api/attribute/"+ref["id"].(string), map[string]any{"name_db": "ref", "type": "ek", "ek_service": "crm", "ek_table": "order"})
	require.Equal(t, []string{}, errorsOf(out))
	assert.Equal(t, before, migrationFiles(t, dir, "shop"), "int на ek того же типа — без миграции")

	colId := uuid.New().String()
	out = a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": colId, "name_db": "user_ref", "type": "ek", "ek_service": "crm", "ek_table": "order"})
	require.Equal(t, []string{}, errorsOf(out))
	created := newFiles(before, migrationFiles(t, dir, "shop"))
	require.Len(t, created, 2, "создание ek — миграция")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/migrations", created[1])), "user_ref")
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/migrations", created[1])), "REFERENCES")

	a.ok("POST", "/api/service/reload", nil)
	colId = attributeNamed(a, "post", "user_ref")["id"].(string)
	a.ok("DELETE", "/api/attribute/"+colId, nil)
	deleted := newFiles(before, migrationFiles(t, dir, "shop"))
	require.Len(t, deleted, 4, "удаление ek — миграция")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/migrations", deleted[3])), "DROP COLUMN user_ref")
}

// newFiles — файлы миграций, которых не было в before.
func newFiles(before, after []string) []string {
	var out []string
	for _, f := range after {
		if !slices.Contains(before, f) {
			out = append(out, f)
		}
	}

	return out
}
