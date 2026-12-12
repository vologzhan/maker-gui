package controller_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Имя FK-колонки — <таблица>_<pk цели>; занятое имя даёт следующий свободный номер (user_id_2).
func TestFkNameSuggestsNextFreeNumber(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	userId := uuid.New().String()
	profileId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": userId, "name": "user"})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": profileId, "name": "profile"})
	fkId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": fkId, "name_db": "user_id", "type": "fk", "fk_table": "user"})

	out := a.ok("POST", "/api/attribute/name", map[string]any{"entity_id": profileId, "id": uuid.New().String(), "fk_table": "user"})

	assert.Equal(t, "user_id_2", out["name"])
	own := a.ok("POST", "/api/attribute/name", map[string]any{"entity_id": profileId, "id": fkId, "fk_table": "user"})
	assert.Equal(t, "user_id", own["name"])
}

// Связующая колонка новой связки — по тому же правилу <таблица>_<pk цели> (№3): у цели с PK uuid —
// post_uuid; связка таблицы с самой собой — номер у второй колонки.
func TestLinkColumnNameFollowsTargetPk(t *testing.T) {
	a := newAPI(t, t.TempDir())
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	for _, name := range []string{"post", "tag"} {
		a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": name})
	}
	pkId := attributeNamed(a, "post", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": "post_tag", "link_tables": []string{"post", "tag"}})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": "post_post", "link_tables": []string{"post", "post"}})

	assert.Equal(t, true, attributeNamed(a, "post_tag", "post_uuid")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_post", "post_uuid")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_post", "post_uuid_2")["link"])
}

// Ручное имя связи bun занимает имя колонки: автоимя FK его пропускает (№3).
func TestFkNameSkipsManualRelationName(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	postId := uuid.New().String()
	for _, name := range []string{"author", "tag"} {
		a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": name})
	}
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": postId, "name": "post"})
	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": uuid.New().String(), "name_db": "author_id", "type": "fk", "fk_table": "author"})
	file := filepath.Join(dir, "shop/entity/post.go")
	require.NoError(t, os.WriteFile(file, []byte(strings.Replace(readFile(t, file), "\tAuthor *Author", "\tTagId *Author", 1)), 0o644))
	a.ok("POST", "/api/service/reload", nil)

	out := a.ok("POST", "/api/attribute/name", map[string]any{"entity_id": entityIdNamed(a, "post"), "id": uuid.New().String(), "fk_table": "tag"})
	assert.Equal(t, "tag_id_2", out["name"])
}
