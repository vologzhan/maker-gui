package controller_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var pkOff = map[string]any{"name_db": "id", "type": "int", "primary_key": false}

const confirmDisable = "Linked columns need confirmation: enable PK, then disable it again."

// postTagRef — newPostTag и x.post_tag_id со ссылкой на связку; миграция применена (перечитывание).
func postTagRef(t *testing.T, dir string) (*api, string) {
	a := newPostTag(t, dir)
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "x"), map[string]any{"id": uuid.New().String(), "name_db": "post_tag_id", "type": "fk", "fk_table": "post_tag"})
	a.ok("POST", "/api/service/reload", nil)
	return a, attributeNamed(a, "post_tag", "id")["id"].(string)
}

// Отключение PK связки, на которую ссылаются (TASK п. 5, №13): без выбора — список, файлы прежние;
// Unlink — ключ составной, ссылка разорвана, у колонки ошибка; ограничение снимается до DROP COLUMN.
func TestDisablePkLinked(t *testing.T) {
	dir := t.TempDir()
	a, pkId := postTagRef(t, dir)
	link := filepath.Join(dir, "shop/entity/post-tag.go")
	before := readFile(t, link)

	linked := pkLinked(a, pkId, pkOff)
	require.NotNil(t, linked)
	rows := linkedRows(t, map[string]any{"linked": linked})
	require.Len(t, rows, 1)
	assert.Equal(t, "unlink", rows["x.post_tag_id"]["default"])
	assert.Equal(t, []any{"unlink", "delete"}, rows["x.post_tag_id"]["actions"])
	assert.Equal(t, before, readFile(t, link))

	code, out := pkEditWith(a, pkId, pkOff, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	src := readFile(t, link)
	assert.NotContains(t, src, "\tId ")
	assert.Contains(t, src, `bun:"post_id,pk"`)
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/x.go")), "fk=post_tag")
	col := attributeNamed(a, "x", "post_tag_id")
	assert.Contains(t, col["errors"], map[string]any{"name": "fk_table", "message": "required"})
	up := currentMigrationUp(a)
	drop := strings.Index(up, "ALTER TABLE x DROP CONSTRAINT x_post_tag_id_fkey")
	require.GreaterOrEqual(t, drop, 0, up)
	assert.Less(t, drop, strings.Index(up, "ALTER TABLE post_tag DROP COLUMN id"), up)
}

// Delete column — ссылающаяся колонка удаляется вместе с отключением.
func TestDisablePkDeleteColumn(t *testing.T) {
	dir := t.TempDir()
	a, pkId := postTagRef(t, dir)
	code, out := pkEditWith(a, pkId, pkOff, map[string]string{"x.post_tag_id": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/x.go")), "post_tag_id")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post-tag.go")), `bun:"post_id,pk"`)
}

// Ссылка связки на себя входит в список (Р3).
func TestDisablePkSelfRef(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "parent_id", "type": "fk", "fk_table": "post_tag", "nullable": true})
	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
	code, out := pkEditWith(a, pkId, pkOff, map[string]string{"post_tag.parent_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	src := readFile(t, filepath.Join(dir, "shop/entity/post-tag.go"))
	assert.Contains(t, src, `bun:"post_id,pk"`)
	assert.NotContains(t, src, "fk=post_tag")
}

// Связка, связанная с этой связкой, — строка-таблица, по умолчанию Unlink (Р3, №30).
func TestDisablePkLinkedLinkTable(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	serviceId := services(a)[0]["id"].(string)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post_tag_x", "link_tables": []string{"post_tag", "x"}})
	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)

	linked := pkLinked(a, pkId, pkOff)
	require.NotNil(t, linked)
	rows := linkedRows(t, map[string]any{"linked": linked})
	assert.Equal(t, "table", rows["post_tag_x"]["kind"])
	assert.Equal(t, "unlink", rows["post_tag_x"]["default"])
	code, out := pkEditWith(a, pkId, pkOff, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/post-tag-x.go")), "fk=post_tag")
	assert.Equal(t, true, entityNamed(a, "post_tag_x")["m2m"])
}

// Наполовину разорванная связка: ошибка primary_key без списка, черновик остаётся. После
// восстановления пары черновик сам ссылки не разрывает (Р1).
func TestDisablePkBrokenPair(t *testing.T) {
	dir := t.TempDir()
	a, pkId := postTagRef(t, dir)
	code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"post_tag": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	x := filepath.Join(dir, "shop/entity/x.go")

	out = a.ok("PUT", "/api/attribute/"+pkId, pkOff)
	assert.Nil(t, out["linked"])
	errs := errorsOf(out)
	require.Len(t, errs, 1)
	assert.True(t, strings.HasPrefix(errs[0], "primary_key: "), errs[0])

	postId := attributeNamed(a, "post_tag", "post_id")["id"].(string)
	out = a.ok("PUT", "/api/attribute/"+postId, map[string]any{"name_db": "post_id", "type": "fk", "fk_table": "x"})
	require.Equal(t, []string{}, errorsOf(out))
	assert.Contains(t, readFile(t, x), "fk=post_tag|id")
	assert.Contains(t, errorsOf(attributeById(a, "post_tag", pkId)), "primary_key: "+confirmDisable)
}
