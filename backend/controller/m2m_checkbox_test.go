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

// Чекбокс m2m (FAQ 2, 11, 18): включение регистрирует связку без пары, выбор пары пишет m2m-связи;
// смена пары переписывает join и сбрасывает ручные имена m2m; снятие возвращает обычную таблицу.
func TestM2mCheckboxToggle(t *testing.T) {
	dir := t.TempDir()
	a := newPlainPostTag(t, dir)
	di := filepath.Join(dir, "shop/repository/di.go")
	post := filepath.Join(dir, "shop/entity/post.go")
	tag := filepath.Join(dir, "shop/entity/tag.go")

	code, _ := putPostTag(a, true)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
	assert.Empty(t, linkIds(a, "post_tag"), "пара не подставляется")
	assert.Empty(t, linkIds(newAPI(t, dir), "post_tag"), "и после перечитывания")
	assert.NotContains(t, readFile(t, post), "m2m:")

	code, _ = putPostTag(a, true, "post_id", "tag_id")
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
	code, _ := putPostTag(a, true, "post_id", "tag_id")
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
// таблица записывается связкой без пары: FK-колонки связующими сами не становятся.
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
	assert.Empty(t, linkIds(a, "post_tag"))
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/repository/di.go")), "db.RegisterModel((*entity.PostTag)(nil))")
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "m2m:")
}

// linkNames — имена связующих колонок таблицы.
func linkNames(a *api, table string) []string {
	out := []string{}
	for _, item := range entityNamed(a, table)["attributes"].([]any) {
		if attr := item.(map[string]any); attr["link"] == true {
			out = append(out, attr["name_db"].(string))
		}
	}
	return out
}

// Выбор таблицы в паре записанной связки создаёт новую FK-колонку на неё; прежняя остаётся обычной.
// Ошибка таблицы не записывает ничего.
func TestM2mPickTables(t *testing.T) {
	dir := t.TempDir()
	a := newPlainPostTag(t, dir)
	linkId := entityIdNamed(a, "post_tag")
	postId := attributeNamed(a, "post_tag", "post_id")["id"].(string)
	src := filepath.Join(dir, "shop/entity/post-tag.go")
	before := readFile(t, src)
	put := func(columns, tables []string) []string {
		return errorsOf(a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "post_tag", "m2m": true, "link_columns": columns, "link_tables": tables}))
	}
	assert.NotEmpty(t, put([]string{postId}, []string{"missing"}))
	assert.Equal(t, []any{postId}, entityNamed(a, "post_tag")["link_columns"])
	assert.Equal(t, []any{"missing"}, entityNamed(a, "post_tag")["link_tables"])
	assert.NotEmpty(t, put([]string{}, []string{"tag"}))
	assert.Equal(t, before, readFile(t, src))

	assert.Empty(t, put([]string{postId}, []string{"tag"}))
	assert.Equal(t, []string{"post_id", "tag_id_2"}, linkNames(a, "post_tag"))
	assert.Equal(t, []string{"post_id", "tag_id_2"}, linkNames(newAPI(t, dir), "post_tag"))
	assert.Equal(t, []any{}, entityNamed(a, "post_tag")["link_tables"])
	assert.Equal(t, false, attributeNamed(a, "post_tag", "tag_id")["link"])

	assert.Empty(t, put([]string{}, []string{"tag", "tag"}))
	assert.Equal(t, []string{"tag_id_3", "tag_id_4"}, linkNames(a, "post_tag"))
}

// Пара таблицы-черновика: таблицы и FK-черновики сохраняются до записи, правка имени их не
// сбрасывает; с именем таблица пишется сразу с парой. Снятая галочка сбрасывает пару.
func TestM2mPickOnDraftTable(t *testing.T) {
	for _, tc := range []struct {
		name          string
		draftColumns  int
		tables, links []string
	}{
		{"таблицы", 0, []string{"post", "tag"}, []string{"post_id", "tag_id"}},
		{"колонка и таблица", 1, []string{"tag"}, []string{"post_id", "tag_id"}},
		{"колонки", 2, []string{}, []string{"post_id", "tag_id"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			a := newAPI(t, dir)
			serviceId := uuid.New().String()
			a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
			for _, name := range []string{"post", "tag"} {
				a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
			}
			linkId := uuid.New().String()
			a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "", "draft": true})
			columns := []string{}
			for _, target := range []string{"post", "tag"}[:tc.draftColumns] {
				id := uuid.New().String()
				columns = append(columns, id)
				a.ok("POST", "/api/attribute/entity/"+linkId, map[string]any{"id": id, "name_db": target + "_id", "type": "fk", "fk_table": target})
			}
			put := func(name string, m2m bool, columns, tables []string) []string {
				return errorsOf(a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": name, "m2m": m2m, "link_columns": columns, "link_tables": tables}))
			}

			assert.Equal(t, []string{"name: required"}, put("", true, columns, tc.tables))
			assert.Len(t, entityNamed(a, "")["link_tables"], len(tc.tables))
			put("", false, nil, nil)
			assert.Empty(t, entityNamed(a, "")["link_tables"])
			assert.Empty(t, entityNamed(a, "")["link_columns"])

			put("", true, columns, tc.tables)
			assert.NotEmpty(t, put("post", true, nil, nil), "имя занято")
			assert.Empty(t, put("post_tag", true, nil, nil))
			assert.Equal(t, false, entityNamed(a, "post_tag")["draft"])
			assert.Len(t, entityNamed(a, "post_tag")["attributes"], 3)
			assert.Equal(t, tc.links, linkNames(a, "post_tag"))
			assert.Equal(t, tc.links, linkNames(newAPI(t, dir), "post_tag"))
		})
	}
}

// Удалённая колонка выбранной пары черновика — ошибка поля, таблица не записывается.
func TestM2mDraftLinkColumnDeleted(t *testing.T) {
	a := newPlainPostTag(t, t.TempDir())
	linkId, columnId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/entity/service/"+services(a)[0]["id"].(string), map[string]any{"id": linkId, "name": "", "draft": true})
	a.ok("POST", "/api/attribute/entity/"+linkId, map[string]any{"id": columnId, "name_db": "post_id", "type": "fk", "fk_table": "post"})
	a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "", "m2m": true, "link_columns": []string{columnId}, "link_tables": []string{"tag"}})
	a.ok("DELETE", "/api/attribute/"+columnId, nil)
	out := a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "link", "m2m": true})
	assert.Equal(t, []string{"link_columns: link column is not a foreign key"}, errorsOf(out))
}

// Порядок пары — как выбрал пользователь: новая колонка в конце файла остаётся первой.
func TestM2mPairKeepsChosenOrder(t *testing.T) {
	a := newPlainPostTag(t, t.TempDir())
	code, _ := putPostTag(a, true, "post_id", "tag_id")
	require.Equal(t, http.StatusOK, code)
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "post_id_2", "type": "fk", "fk_table": "post"})

	code, out := putPostTag(a, true, "post_id_2", "tag_id")
	require.Equal(t, http.StatusOK, code, "%v", out)
	want := []any{attributeNamed(a, "post_tag", "post_id_2")["id"], attributeNamed(a, "post_tag", "tag_id")["id"]}
	assert.Equal(t, want, entityNamed(a, "post_tag")["link_columns"])

	a.ok("PUT", "/api/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"name": "post_label", "m2m": true, "link_columns": []string{}})
	assert.Equal(t, want, entityNamed(a, "post_label")["link_columns"], "переименование порядок не меняет")
}
