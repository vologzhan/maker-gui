package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dupDraft — записанная таблица name и черновик с тем же именем: имя занято, черновик не
// записывается. Ответ — id черновика.
func dupDraft(a *api, serviceId, name string) string {
	a.t.Helper()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	id := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": id, "name": name, "draft": true})
	return id
}

// draftLink — связка-черновик name с целями targets.
func draftLink(a *api, serviceId, name string, targets ...string) string {
	a.t.Helper()
	id := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": id, "name": name, "link_tables": targets, "draft": true})
	return id
}

// assertUnlinked — колонка после Unlink: записана, обычная, тип typ по PK удалённой таблицы.
func assertUnlinked(t *testing.T, col map[string]any, typ string) {
	t.Helper()
	require.NotNil(t, col)
	assert.Equal(t, false, col["draft"])
	assert.Equal(t, typ, col["type"])
	assert.Equal(t, "", col["fk_table"])
	assert.Equal(t, false, col["link"])
	assert.Equal(t, []any{}, col["errors"])
}

// Unlink незаписанной связки: обычная таблица с FK на оставшуюся цель и колонкой int вместо
// удалённой. Так же после перечитывания.
func TestUnlinkDraftLinkDropsM2m(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	sid := services(a)[0]["id"].(string)
	tagId := dupDraft(a, sid, "tag")
	draftLink(a, sid, "post_tag", "post", tagId)

	code, out := deleteWith(a, tagId, map[string]string{"post_tag": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.FileExists(t, filepath.Join(dir, "shop/entity/post-tag.go"))
	for _, a := range []*api{a, newAPI(t, dir)} {
		assert.Equal(t, false, entityNamed(a, "post_tag")["m2m"])
		post := attributeNamed(a, "post_tag", "post_id")
		assert.Equal(t, false, post["link"])
		assert.Equal(t, "post", post["fk_table"])
		assert.Equal(t, false, post["draft"])
		assertUnlinked(t, attributeNamed(a, "post_tag", "tag_id"), "int")
	}
}

// Незаписанный сервис: после Unlink связку переименовали, запись сервиса пишет её обычной таблицей с FK на post.
func TestUnlinkDraftLinkInDraftService(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"draft": true, "id": sid, "name": ""})
	postId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": postId, "name": "post", "draft": true})
	tagId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": tagId, "name": "tag", "draft": true})
	linkId := draftLink(a, sid, "post_tag", postId, tagId)

	code, out := deleteWith(a, tagId, map[string]string{"post_tag": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "post_tags"})
	assert.Equal(t, false, entityNamed(a, "post_tags")["m2m"])
	a.ok("PUT", "/api/service/"+sid, map[string]any{"name": "shop"})

	assert.FileExists(t, filepath.Join(dir, "shop/entity/post-tags.go"))
	assert.Equal(t, false, entityNamed(a, "post_tags")["m2m"])
	assert.Equal(t, "post", attributeNamed(a, "post_tags", "post_id")["fk_table"])
	assertUnlinked(t, attributeNamed(a, "post_tags", "tag_id"), "int")
}

// Оставшаяся цель незаписана: таблица записана обычной, колонка на цель — черновик, пока цель не
// запишется; у безымянной удалённой цели имя колонки пустое, она ждёт имени. Повторное удаление
// цели видит обычную колонку.
func TestUnlinkDraftLinkUnsavedTarget(t *testing.T) {
	setup := func(t *testing.T) (*api, string, string) {
		dir := t.TempDir()
		a := userPost(t, dir)
		sid := services(a)[0]["id"].(string)
		newsId := dupDraft(a, sid, "news")
		tagId := uuid.New().String()
		a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": tagId, "name": "", "draft": true})
		draftLink(a, sid, "news_tag", newsId, tagId)
		code, out := deleteWith(a, tagId, map[string]string{"news_tag": "unlink"})
		require.Equal(t, http.StatusOK, code, "%v", out)
		return a, dir, newsId
	}

	t.Run("цель записана", func(t *testing.T) {
		a, dir, newsId := setup(t)
		assert.FileExists(t, filepath.Join(dir, "shop/entity/news-tag.go"))
		news := attributeNamed(a, "news_tag", "news_id")
		assert.Equal(t, true, news["draft"])
		assert.Equal(t, "news", news["fk_table"])
		assert.Equal(t, false, entityNamed(a, "news_tag")["draft"])
		unnamed := attributeNamed(a, "news_tag", "")
		assert.Equal(t, "int", unnamed["type"])
		assert.Equal(t, []any{map[string]any{"name": "name_db", "message": "required", "confirm": false}}, unnamed["errors"])

		for _, e := range list(services(a)[0]["entities"]) {
			if e["name"] == "news" && e["id"] != newsId {
				a.ok("PUT", "/api/entity/"+e["id"].(string), map[string]any{"name": "old_news"})
			}
		}
		assert.Equal(t, false, entityNamed(a, "news_tag")["m2m"])
		news = attributeNamed(a, "news_tag", "news_id")
		assert.Equal(t, false, news["draft"])
		assert.Equal(t, "news", news["fk_table"])
	})

	t.Run("Unlink", func(t *testing.T) {
		a, _, newsId := setup(t)
		code, out := deleteWith(a, newsId, map[string]string{"news_tag.news_id": "unlink"})
		require.Equal(t, http.StatusOK, code, "%v", out)
		assertUnlinked(t, attributeNamed(a, "news_tag", "news_id"), "int")
	})
}

// Связка таблицы с собой (№33): удаляется её незаписанная цель — обычная таблица с PK,
// обе колонки — int.
func TestUnlinkDraftSelfLink(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	sid := services(a)[0]["id"].(string)
	tagId := dupDraft(a, sid, "tag")
	draftLink(a, sid, "tag_tag", tagId, tagId)

	code, out := deleteWith(a, tagId, map[string]string{"tag_tag": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	file := filepath.Join(dir, "shop/entity/tag-tag.go")
	require.FileExists(t, file)
	assert.Contains(t, readFile(t, file), "\tId ")
	assert.Equal(t, false, entityNamed(a, "tag_tag")["m2m"])
	assertUnlinked(t, attributeNamed(a, "tag_tag", "tag_id"), "int")
	assertUnlinked(t, attributeNamed(a, "tag_tag", "tag_id_2"), "int")
}
