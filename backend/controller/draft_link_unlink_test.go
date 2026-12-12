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

func assertUnlinked(t *testing.T, col map[string]any) {
	t.Helper()
	require.NotNil(t, col)
	assert.Equal(t, true, col["draft"])
	assert.Equal(t, "fk", col["type"])
	assert.Equal(t, "", col["fk_table"])
	assert.Contains(t, col["errors"], map[string]any{"name": "fk_table", "message": "required"})
}

func chooseTable(t *testing.T, a *api, col map[string]any, table string) {
	t.Helper()
	out := a.ok("PUT", "/api/attribute/"+col["id"].(string), map[string]any{"name_db": col["name_db"], "type": "fk", "fk_table": table})
	require.Equal(t, []string{}, errorsOf(out))
}

// Unlink незаписанной связки сохраняет many-to-many (№32, Р4): таблица и колонка на оставшуюся
// цель записаны, вторая колонка — черновик без таблицы; выбор таблицы восстанавливает связку.
// Так же после перечитывания и с выключенным PK (до второй цели таблица с PK).
func TestUnlinkDraftLinkKeepsM2m(t *testing.T) {
	for _, mode := range []string{"plain", "reload", "pk off"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			a := userPost(t, dir)
			sid := services(a)[0]["id"].(string)
			tagId := dupDraft(a, sid, "tag")
			draftLink(a, sid, "post_tag", "post", tagId)
			if mode == "pk off" {
				pk := attributeNamed(a, "post_tag", "id")
				a.ok("PUT", "/api/attribute/"+pk["id"].(string), map[string]any{"name_db": "id", "type": "int", "primary_key": false})
			}

			code, out := deleteWith(a, tagId, map[string]string{"post_tag": "unlink"})
			require.Equal(t, http.StatusOK, code, "%v", out)
			file := filepath.Join(dir, "shop/entity/post-tag.go")
			require.FileExists(t, file)
			assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
			post := attributeNamed(a, "post_tag", "post_id")
			assert.Equal(t, true, post["link"])
			assert.Equal(t, "post", post["fk_table"])
			assert.Equal(t, false, post["draft"])
			assertUnlinked(t, attributeNamed(a, "post_tag", "tag_id"))
			if mode == "pk off" {
				assert.Contains(t, readFile(t, file), "\tId ")
				assert.NotEmpty(t, attributeNamed(a, "post_tag", "id")["errors"])
			}
			if mode == "reload" {
				a.ok("POST", "/api/service/reload", nil)
			}

			chooseTable(t, a, attributeNamed(a, "post_tag", "tag_id"), "user")
			assert.Equal(t, true, attributeNamed(a, "post_tag", "post_id")["link"])
			assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])
			assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/user.go")), "m2m:post_tag,")
			assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "m2m:post_tag,")
			if mode == "pk off" {
				src := readFile(t, file)
				assert.NotContains(t, src, "\tId ")
				assert.Contains(t, src, `bun:"post_id,pk"`)
				assert.Contains(t, src, `bun:"tag_id,pk"`)
			}
		})
	}
}

// Незаписанный сервис: после Unlink связку переименовали, запись сервиса пишет её с колонкой на post.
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
	assert.Equal(t, true, entityNamed(a, "post_tags")["m2m"])
	a.ok("PUT", "/api/service/"+sid, map[string]any{"name": "shop"})

	assert.FileExists(t, filepath.Join(dir, "shop/entity/post-tags.go"))
	assert.Equal(t, true, entityNamed(a, "post_tags")["m2m"])
	assert.Equal(t, true, attributeNamed(a, "post_tags", "post_id")["link"])
	assertUnlinked(t, attributeNamed(a, "post_tags", "tag_id"))
}

// Оставшаяся цель незаписана: связка и колонка на неё — черновики, пока цель не запишется; у
// безымянной удалённой цели имя колонки пустое. Повторное удаление цели видит связку по паре.
func TestUnlinkDraftLinkUnsavedTarget(t *testing.T) {
	setup := func(t *testing.T) (*api, string, string, string) {
		dir := t.TempDir()
		a := userPost(t, dir)
		sid := services(a)[0]["id"].(string)
		newsId := dupDraft(a, sid, "news")
		tagId := uuid.New().String()
		a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": tagId, "name": "", "draft": true})
		linkId := draftLink(a, sid, "news_tag", newsId, tagId)
		code, out := deleteWith(a, tagId, map[string]string{"news_tag": "unlink"})
		require.Equal(t, http.StatusOK, code, "%v", out)
		return a, dir, newsId, linkId
	}

	t.Run("цель записана", func(t *testing.T) {
		a, dir, newsId, _ := setup(t)
		assert.NoFileExists(t, filepath.Join(dir, "shop/entity/news-tag.go"))
		news := attributeNamed(a, "news_tag", "news_id")
		assert.Equal(t, true, news["draft"])
		assert.Equal(t, "news", news["fk_table"])
		assert.Equal(t, true, entityNamed(a, "news_tag")["draft"])
		assertUnlinked(t, attributeNamed(a, "news_tag", ""))

		for _, e := range list(services(a)[0]["entities"]) {
			if e["name"] == "news" && e["id"] != newsId {
				a.ok("PUT", "/api/entity/"+e["id"].(string), map[string]any{"name": "old_news"})
			}
		}
		assert.FileExists(t, filepath.Join(dir, "shop/entity/news-tag.go"))
		assert.Equal(t, true, entityNamed(a, "news_tag")["m2m"])
		assert.Equal(t, true, attributeNamed(a, "news_tag", "news_id")["link"])
		assert.Equal(t, "news", attributeNamed(a, "news_tag", "news_id")["fk_table"])
	})

	t.Run("Delete table", func(t *testing.T) {
		a, _, newsId, linkId := setup(t)
		out := a.ok("DELETE", "/api/entity/"+newsId, map[string]any{"preview": true})
		rows := linkedRows(t, out)
		require.Contains(t, rows, "news_tag")
		assert.Equal(t, "table", rows["news_tag"]["kind"])
		code, out := deleteWith(a, newsId, map[string]string{"news_tag": "delete"})
		require.Equal(t, http.StatusOK, code, "%v", out)
		for _, e := range list(services(a)[0]["entities"]) {
			assert.NotEqual(t, linkId, e["id"])
		}
	})

	t.Run("Unlink", func(t *testing.T) {
		a, _, newsId, _ := setup(t)
		code, out := deleteWith(a, newsId, map[string]string{"news_tag": "unlink"})
		require.Equal(t, http.StatusOK, code, "%v", out)
		assertUnlinked(t, attributeNamed(a, "news_tag", "news_id"))
	})
}

// Связка таблицы с собой (№33): удаляется её незаписанная цель — таблица с PK и many-to-many,
// обе колонки — черновики без таблицы; выбор таблиц восстанавливает связку.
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
	assert.Equal(t, true, entityNamed(a, "tag_tag")["m2m"])
	assertUnlinked(t, attributeNamed(a, "tag_tag", "tag_id"))
	assertUnlinked(t, attributeNamed(a, "tag_tag", "tag_id_2"))

	chooseTable(t, a, attributeNamed(a, "tag_tag", "tag_id"), "post")
	chooseTable(t, a, attributeNamed(a, "tag_tag", "tag_id_2"), "post")
	assert.Equal(t, true, attributeNamed(a, "tag_tag", "tag_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "tag_tag", "tag_id_2")["link"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "m2m:tag_tag,")
}
