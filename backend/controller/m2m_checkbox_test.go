package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newPlainPostTag — сервис shop с таблицами post, tag и обычной таблицей post_tag с FK post_id, tag_id.
func newPlainPostTag(t *testing.T, dir string) *api {
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"post", "tag", "post_tag"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	linkId := entityIdNamed(a, "post_tag")
	for _, target := range []string{"post", "tag"} {
		a.ok("POST", "/api/attribute/entity/"+linkId, map[string]any{"id": uuid.New().String(), "name_db": target + "_id", "type": "fk", "fk_table": target})
	}
	return a
}

// putPostTag — PUT /api/entity связки post_tag с полным состоянием формы; columns — имена колонок пары.
func putPostTag(a *api, m2m bool, columns ...string) (int, map[string]any) {
	a.t.Helper()
	ids := []string{}
	for _, name := range columns {
		ids = append(ids, attributeNamed(a, "post_tag", name)["id"].(string))
	}
	return a.do("PUT", "/api/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"name": "post_tag", "m2m": m2m, "link_columns": ids})
}

// Чекбокс m2m (FAQ 2, 9, 11, 18): включение регистрирует связку и пишет m2m-связи по правилу №9;
// смена пары переписывает join и сбрасывает ручные имена m2m; снятие возвращает обычную таблицу.
func TestM2mCheckboxToggle(t *testing.T) {
	dir := t.TempDir()
	a := newPlainPostTag(t, dir)
	di := filepath.Join(dir, "shop/repository/di.go")
	post := filepath.Join(dir, "shop/entity/post.go")
	tag := filepath.Join(dir, "shop/entity/tag.go")

	code, _ := putPostTag(a, true)
	require.Equal(t, http.StatusOK, code)
	assert.Contains(t, readFile(t, di), "db.RegisterModel((*entity.PostTag)(nil))")
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "post_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])
	assert.Contains(t, readFile(t, post), "`bun:\"m2m:post_tag,join:Post=Tag\"`")

	// ручное имя m2m; новая пара post_id, main_tag_id — join другой, имя снова автоимя
	a.ok("PUT", "/api/relation/"+relationOf(a, "tag", "m2m")["id"].(string), map[string]any{"name": "Articles"})
	assert.Contains(t, readFile(t, tag), "\tArticles []Post")
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "main_tag_id", "type": "fk", "fk_table": "tag"})
	code, _ = putPostTag(a, true, "main_tag_id", "post_id")
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, false, attributeNamed(a, "post_tag", "tag_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "main_tag_id")["link"])
	assert.Contains(t, readFile(t, post), "`bun:\"m2m:post_tag,join:Post=MainTag\"`")
	assert.Regexp(t, "\tPosts +\\[\\]Post +`bun:\"m2m:post_tag,join:MainTag=Post\"`", readFile(t, tag))
	assert.NotContains(t, readFile(t, tag), "Articles")
	a.ok("DELETE", "/api/attribute/"+attributeNamed(a, "post_tag", "tag_id")["id"].(string), nil)

	// пара сохраняется при смене FK-таблицы связующей колонки (FAQ 14)
	mainTagId := attributeNamed(a, "post_tag", "main_tag_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+mainTagId, map[string]any{"name_db": "main_tag_id", "type": "fk", "fk_table": "post"})
	assert.Equal(t, true, attributeNamed(a, "post_tag", "main_tag_id")["link"])
	a.ok("PUT", "/api/attribute/"+mainTagId, map[string]any{"name_db": "main_tag_id", "type": "fk", "fk_table": "tag"})
	assert.Equal(t, true, attributeNamed(a, "post_tag", "main_tag_id")["link"])

	// снятие: регистрации и m2m-связей нет, бывшая связующая удаляется, обратные связи обычные
	code, _ = putPostTag(a, false)
	require.Equal(t, http.StatusOK, code)
	assert.NotContains(t, readFile(t, di), "RegisterModel")
	assert.NotContains(t, readFile(t, post), "m2m:")
	assert.NotContains(t, readFile(t, tag), "m2m:")
	assert.Contains(t, readFile(t, tag), "`bun:\"rel:has-many,join:id=main_tag_id\"`")
	assert.Equal(t, false, entityNamed(a, "post_tag")["m2m"])
	assert.Empty(t, linkIds(a, "post_tag"))
	a.ok("DELETE", "/api/attribute/"+mainTagId, nil)
}

// Неверные link_columns — ошибки полей, связка не записывается: при снятой галочке, одна колонка,
// одинаковые, не FK, чужая таблица.
func TestM2mCheckboxBadLinkColumns(t *testing.T) {
	dir := t.TempDir()
	a := newPlainPostTag(t, dir)
	linkId := entityIdNamed(a, "post_tag")
	postId := attributeNamed(a, "post_tag", "post_id")["id"].(string)
	tagId := attributeNamed(a, "post_tag", "tag_id")["id"].(string)
	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
	foreign := attributeNamed(a, "post", "id")["id"].(string)
	di := filepath.Join(dir, "shop/repository/di.go")
	before := readFile(t, di)
	for _, body := range []map[string]any{
		{"m2m": false, "link_columns": []string{postId, tagId}},
		{"m2m": true, "link_columns": []string{postId}},
		{"m2m": true, "link_columns": []string{postId, postId}},
		{"m2m": true, "link_columns": []string{postId, pkId}},
		{"m2m": true, "link_columns": []string{postId, foreign}},
		{"m2m": true, "link_columns": []string{postId, uuid.New().String()}},
	} {
		body["name"] = "post_tag"
		assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/entity/"+linkId, body)), body)
	}
	assert.Equal(t, before, readFile(t, di))
	assert.Equal(t, []string{}, errorsOf(a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "post_tag", "m2m": false})))
	assert.Equal(t, false, entityNamed(a, "post_tag")["m2m"])
	assert.Equal(t, false, entityNamed(a, "post_tag")["draft"])
}

// Черновик поверх связующей колонки после смены пары — не связующий в дереве.
func TestM2mCheckboxDraftOverLink(t *testing.T) {
	a := newPlainPostTag(t, t.TempDir())
	code, _ := putPostTag(a, true)
	require.Equal(t, http.StatusOK, code)
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "main_tag_id", "type": "fk", "fk_table": "tag"})
	tagId := attributeNamed(a, "post_tag", "tag_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+tagId, map[string]any{"name_db": "tag_id", "type": "fk", "fk_table": ""})
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["draft"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])

	code, _ = putPostTag(a, true, "post_id", "main_tag_id")
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["draft"])
	assert.Equal(t, false, attributeNamed(a, "post_tag", "tag_id")["link"])
}

// Галочка m2m у таблицы-черновика без имени и целей: сохраняется, снимается, а после ввода имени
// таблица записывается связкой, и её две FK-колонки становятся связующими.
func TestM2mCheckboxOnDraftTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"post", "tag"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	linkId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "", "link_tables": []string{}, "draft": true})

	for _, m2m := range []bool{true, false, true} {
		a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "", "m2m": m2m, "link_columns": []string{}})
		assert.Equal(t, m2m, entityNamed(a, "")["m2m"])
		assert.Equal(t, true, entityNamed(a, "")["draft"])
	}
	for _, target := range []string{"post", "tag"} {
		a.ok("POST", "/api/attribute/entity/"+linkId, map[string]any{"id": uuid.New().String(), "name_db": target + "_id", "type": "fk", "fk_table": target})
	}

	a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "post_tag", "m2m": true, "link_columns": []string{}})
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
	assert.Equal(t, false, entityNamed(a, "post_tag")["draft"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "post_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/repository/di.go")), "db.RegisterModel((*entity.PostTag)(nil))")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "`bun:\"m2m:post_tag,join:Post=Tag\"`")
}
