package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// renameWith — PUT таблицы id с именем name: без выбора приходит список, затем повтор с выбором
// actions (текст строки → действие, остальные — по умолчанию).
func renameWith(a *api, id, name string, actions map[string]string) (int, map[string]any) {
	a.t.Helper()
	first := a.ok("PUT", "/api/entity/"+id, map[string]any{"name": name})
	linked, ok := first["linked"].(map[string]any)
	require.True(a.t, ok, "linked в ответе: %v", first)
	choices := []map[string]any{}
	for _, l := range list(linked["links"]) {
		action, ok := actions[l["text"].(string)]
		if !ok {
			action = l["default"].(string)
		}
		choices = append(choices, map[string]any{"id": l["id"], "action": action})
	}
	return a.do("PUT", "/api/entity/"+id, map[string]any{"name": name, "version": linked["version"], "choices": choices})
}

// userProfile — сервис shop с таблицами user и profile.user_id; миграция применена (перечитывание).
func userProfile(t *testing.T, dir string) (*api, string) {
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	userId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": userId, "name": "user"})
	profileId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": profileId, "name": "profile"})
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})
	a.ok("POST", "/api/service/reload", nil)
	return a, services(a)[0]["id"].(string)
}

// Переименование таблицы (TASK п. 2, №10, №20): без выбора — список, ничего не записано и
// черновика нет; Rename — колонка переименована (RENAME COLUMN); Keep — имя прежнее, ссылка новая.
func TestRenameTableLinked(t *testing.T) {
	dir := t.TempDir()
	a, _ := userProfile(t, dir)
	profile := filepath.Join(dir, "shop/entity/profile.go")
	before := readFile(t, profile)
	userId := entityIdNamed(a, "user")

	out := a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "account"})
	rows := linkedRows(t, out)
	require.Len(t, rows, 1)
	assert.Equal(t, "account_id", rows["profile.user_id"]["new_name"])
	assert.Equal(t, "rename", rows["profile.user_id"]["default"])
	assert.Equal(t, before, readFile(t, profile))
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))
	assert.Equal(t, false, entityNamed(a, "user")["draft"])

	code, out := renameWith(a, userId, "account", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.Equal(t, []any{}, out["errors"])
	src := readFile(t, profile)
	assert.Contains(t, src, `bun:"account_id"`)
	assert.Contains(t, src, "fk=account|id")
	up := currentMigrationUp(a)
	assert.Contains(t, up, "RENAME COLUMN user_id TO account_id")
	assert.NotContains(t, up, "DROP COLUMN")
	assert.NotContains(t, up, "ADD COLUMN")

	dir = t.TempDir()
	a, _ = userProfile(t, dir)
	code, out = renameWith(a, entityIdNamed(a, "user"), "account", map[string]string{"profile.user_id": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	col := attributeNamed(a, "profile", "user_id")
	require.NotNil(t, col)
	assert.Equal(t, "account", col["fk_table"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/profile.go")), "fk=account|id")
}

// Части имени FK-колонки независимы: смена типа PK предлагает новое окончание (inviter_id →
// inviter_uuid), переименование таблицы — новое имя таблицы (user_fk → people_fk).
func TestRenameFkNameParts(t *testing.T) {
	dir := t.TempDir()
	a, _ := userProfile(t, dir)
	profileId := entityIdNamed(a, "profile")
	for _, name := range []string{"inviter_id", "user_fk"} {
		a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": name, "type": "fk", "fk_table": "user"})
	}
	a.ok("POST", "/api/service/reload", nil)

	pk := attributeNamed(a, "user", "id")["id"].(string)
	body := map[string]any{"name_db": "id", "type": "uuid", "primary_key": true}
	out := a.ok("PUT", "/api/attribute/"+pk, body)
	rows := linkedRows(t, out)
	require.Len(t, rows, 3)
	assert.Equal(t, "user_uuid", rows["profile.user_id"]["new_name"])
	assert.Equal(t, "inviter_uuid", rows["profile.inviter_id"]["new_name"])
	choices := []map[string]any{}
	for _, l := range rows {
		choices = append(choices, map[string]any{"id": l["id"], "action": "rename"})
	}
	body["version"], body["choices"] = out["linked"].(map[string]any)["version"], choices
	a.ok("PUT", "/api/attribute/"+pk, body)
	require.NotNil(t, attributeNamed(a, "profile", "inviter_uuid"))

	userId := entityIdNamed(a, "user")
	rows = linkedRows(t, a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "people"}))
	require.Len(t, rows, 2)
	assert.Equal(t, "people_uuid", rows["profile.user_uuid"]["new_name"])
	assert.Equal(t, "people_fk", rows["profile.user_fk"]["new_name"])
	code, out := renameWith(a, userId, "people", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	src := readFile(t, filepath.Join(dir, "shop/entity/profile.go"))
	for _, name := range []string{"people_uuid", "people_fk", "inviter_uuid"} {
		assert.Contains(t, src, `bun:"`+name+`"`)
	}
}

// Связка и имена второго уровня (№4, №21): post_tag → article_tag, log.post_tag_id → article_tag_id;
// ручное имя связи bun сохраняется.
func TestRenameTableLinkTables(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	serviceId := services(a)[0]["id"].(string)
	logId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": logId, "name": "log"})
	a.ok("POST", "/api/attribute/entity/"+logId, map[string]any{"id": uuid.New().String(), "name_db": "post_tag_id", "type": "fk", "fk_table": "post_tag"})
	a.ok("PUT", "/api/relation/"+relationOf(a, "log", "belongs-to")["id"].(string), map[string]any{"name": "Entry"})

	postId := entityIdNamed(a, "post")
	out := a.ok("PUT", "/api/entity/"+postId, map[string]any{"name": "article"})
	rows := linkedRows(t, out)
	assert.Equal(t, "article_tag", rows["post_tag"]["new_name"])
	assert.Equal(t, "article_tag_id", rows["log.post_tag_id"]["new_name"])
	assert.Equal(t, "article_id", rows["post_tag.post_id"]["new_name"])

	code, out := renameWith(a, postId, "article", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.FileExists(t, filepath.Join(dir, "shop/entity/article-tag.go"))
	assert.NotNil(t, attributeNamed(a, "article_tag", "article_id"))
	logSrc := readFile(t, filepath.Join(dir, "shop/entity/log.go"))
	assert.Contains(t, logSrc, "fk=article_tag|id")
	assert.Contains(t, logSrc, `bun:"article_tag_id"`)
	assert.Contains(t, logSrc, "\tEntry *ArticleTag")
	goServiceBuild(t, filepath.Join(dir, "shop"))
}

// Неверное имя — ошибка поля и черновик, без списка (UX §4 п. 3).
func TestRenameTableInvalidName(t *testing.T) {
	dir := t.TempDir()
	a, _ := userProfile(t, dir)
	userId := entityIdNamed(a, "user")
	out := a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "Bad Name"})
	assert.Nil(t, out["linked"])
	assert.NotEmpty(t, errorsOf(out))
	assert.Equal(t, true, entityNamed(a, "Bad Name")["draft"])
}

// Черновики того же сервиса следуют за именем (№18): черновик колонки с автоименем в списке и
// переименован; черновик с ручным именем — только ссылка.
func TestRenameTableDraftColumns(t *testing.T) {
	dir := t.TempDir()
	a, serviceId := userProfile(t, dir)
	archiveId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": archiveId, "name": "Archive", "draft": true})
	autoId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+archiveId, map[string]any{"id": autoId, "name_db": "user_id", "type": "fk", "fk_table": "user", "draft": true})
	manualId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+archiveId, map[string]any{"id": manualId, "name_db": "owner", "type": "fk", "fk_table": "user", "draft": true})

	userId := entityIdNamed(a, "user")
	out := a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "account"})
	rows := linkedRows(t, out)
	require.Contains(t, rows, "Archive.user_id")
	assert.Equal(t, true, rows["Archive.user_id"]["draft"])
	assert.NotContains(t, rows, "Archive.owner")

	code, out := renameWith(a, userId, "account", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	auto := attributeById(a, "Archive", autoId)
	assert.Equal(t, "account_id", auto["name_db"])
	assert.Equal(t, "account", auto["fk_table"])
	manual := attributeById(a, "Archive", manualId)
	assert.Equal(t, "owner", manual["name_db"])
	assert.Equal(t, "account", manual["fk_table"])
}

// Таблица в незаписанном сервисе: список строится, меняются только черновики.
func TestRenameTableInDraftService(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"draft": true, "id": sid, "name": ""})
	userId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": userId, "name": "user", "draft": true})
	profileId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": profileId, "name": "profile", "draft": true})
	colId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": colId, "name_db": "user_id", "type": "fk", "fk_table": userId, "draft": true})

	code, out := renameWith(a, userId, "account", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, "account_id", attributeById(a, "profile", colId)["name_db"])
	assert.Equal(t, true, entityNamed(a, "account")["draft"])

	a.ok("PUT", "/api/service/"+sid, map[string]any{"name": "shop"})
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/profile.go")), "fk=account|id")
}

const confirmLinked = "Linked records need confirmation: restore the old name, then enter the new one again."

// Р1 (№29): имя освободилось — черновик со связями сам не записывается, ошибка у name, файлы
// прежние; без ссылок записывается сам; после возврата старого имени и повтора — список.
func TestRenameTableDeferred(t *testing.T) {
	dir := t.TempDir()
	a, serviceId := userProfile(t, dir)
	for _, name := range []string{"account", "solo"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	lonelyId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": lonelyId, "name": "lonely"})
	userId := entityIdNamed(a, "user")
	profile := filepath.Join(dir, "shop/entity/profile.go")
	before := readFile(t, profile)

	require.NotEmpty(t, errorsOf(a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "account"})))
	require.NotEmpty(t, errorsOf(a.ok("PUT", "/api/entity/"+lonelyId, map[string]any{"name": "solo"})))
	for _, name := range []string{"account", "solo"} {
		for _, e := range list(services(a)[0]["entities"]) {
			if e["name"] == name && e["id"] != userId && e["id"] != lonelyId {
				a.ok("DELETE", "/api/entity/"+e["id"].(string), map[string]any{"version": "", "choices": []any{}})
			}
		}
	}

	assert.FileExists(t, filepath.Join(dir, "shop/entity/solo.go"), "без ссылок записался сам")
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/lonely.go"))
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))
	assert.Equal(t, before, readFile(t, profile))
	assert.Contains(t, errorsOf(entityNamed(a, "account")), "name: "+confirmLinked)

	out := a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "user"})
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Equal(t, false, entityNamed(a, "user")["draft"])
	out = a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "account"})
	assert.Len(t, linkedRows(t, out), 1)
}

// Запись с выбором не удалась (пара связки неверна) — 400, черновика нет, файлы прежние.
func TestRenameTableConfirmedFails(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	serviceId := services(a)[0]["id"].(string)
	logId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": logId, "name": "log"})
	a.ok("POST", "/api/attribute/entity/"+logId, map[string]any{"id": uuid.New().String(), "name_db": "post_tag_id", "type": "fk", "fk_table": "post_tag"})
	linkId := entityIdNamed(a, "post_tag")
	body := map[string]any{"name": "pt", "m2m": true, "link_columns": []string{uuid.New().String(), uuid.New().String()}}
	before := readFile(t, filepath.Join(dir, "shop/entity/log.go"))

	linked := a.ok("PUT", "/api/entity/"+linkId, body)["linked"].(map[string]any)
	l := list(linked["links"])[0]
	body["version"], body["choices"] = linked["version"], []any{map[string]any{"id": l["id"], "action": "rename"}}
	code, out := a.do("PUT", "/api/entity/"+linkId, body)
	assert.Equal(t, http.StatusBadRequest, code, "%v", out)
	assert.Equal(t, false, entityNamed(a, "post_tag")["draft"])
	assert.Equal(t, before, readFile(t, filepath.Join(dir, "shop/entity/log.go")))
}

// Записанная связка с черновиком поверх связующей колонки: черновик ведёт на дубль tag.
// Переименование дубля предлагает только то, что выполнит: автоимя черновика колонки.
func TestRenameDraftTableWrittenLink(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	serviceId := services(a)[0]["id"].(string)
	draftId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": draftId, "name": "tag", "draft": true})
	colId := attributeNamed(a, "post_tag", "tag_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+colId, map[string]any{"name_db": "tag_id", "type": "fk", "fk_table": draftId})

	rows := linkedRows(t, a.ok("PUT", "/api/entity/"+draftId, map[string]any{"name": "label"}))
	assert.Len(t, rows, 1)
	require.Contains(t, rows, "post_tag.tag_id")

	code, out := renameWith(a, draftId, "label", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, "label", attributeNamed(a, "post_tag", "label_id")["fk_table"])
}

// У записанной колонки user_id черновик tag_id → незаписанная tag: имя в черновике — автоимя (№18),
// после tag → label колонка записывается как label_id.
func TestRenameDraftTableDraftLayer(t *testing.T) {
	dir := t.TempDir()
	a, serviceId := userProfile(t, dir)
	draftId := dupDraft(a, serviceId, "tag")
	colId := attributeNamed(a, "profile", "user_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+colId, map[string]any{"name_db": "tag_id", "type": "fk", "fk_table": draftId})

	rows := linkedRows(t, a.ok("PUT", "/api/entity/"+draftId, map[string]any{"name": "label"}))
	require.Contains(t, rows, "profile.tag_id")
	code, out := renameWith(a, draftId, "label", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	src := readFile(t, filepath.Join(dir, "shop/entity/profile.go"))
	assert.Contains(t, src, `bun:"label_id"`)
	assert.Contains(t, src, "fk=label|id")
}

// Имя связки собирается в прежнее имя корня: оно занято, связка получает номер, запись проходит.
func TestRenameTableLinkGetsRootName(t *testing.T) {
	dir := t.TempDir()
	a, serviceId := userProfile(t, dir)
	for _, name := range []string{"member_role", "role"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "member_role_role", "link_tables": []string{"member_role", "role"}})

	code, out := renameWith(a, entityIdNamed(a, "member_role"), "member", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.FileExists(t, filepath.Join(dir, "shop/entity/member.go"))
	assert.FileExists(t, filepath.Join(dir, "shop/entity/member-role-2.go"))
}
