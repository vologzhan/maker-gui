package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pkLinked — linked ответа PUT колонки body; nil — список не пришёл.
func pkLinked(a *api, id string, body map[string]any) map[string]any {
	a.t.Helper()
	linked, _ := a.ok("PUT", "/api/attribute/"+id, body)["linked"].(map[string]any)
	return linked
}

// pkEditWith — PUT колонки id: без выбора приходит список, затем повтор с выбором actions
// (текст строки → действие, остальные — по умолчанию).
func pkEditWith(a *api, id string, body map[string]any, actions map[string]string) (int, map[string]any) {
	a.t.Helper()
	linked := pkLinked(a, id, body)
	require.NotNil(a.t, linked)
	choices := []map[string]any{}
	for _, l := range list(linked["links"]) {
		action, ok := actions[l["text"].(string)]
		if !ok {
			action = l["default"].(string)
		}
		choices = append(choices, map[string]any{"id": l["id"], "action": action})
	}
	confirmed := map[string]any{"version": linked["version"], "choices": choices}
	for k, v := range body {
		confirmed[k] = v
	}
	return a.do("PUT", "/api/attribute/"+id, confirmed)
}

// pkKeep — PUT колонки id; пришёл список — повтор с Keep в строках ссылок, сам PK — Rename.
func pkKeep(a *api, id string, body map[string]any) {
	a.t.Helper()
	linked := pkLinked(a, id, body)
	if linked == nil {
		return
	}
	choices := []map[string]any{}
	for _, l := range list(linked["links"]) {
		action := "keep"
		if l["id"] == id {
			action = "rename"
		}
		choices = append(choices, map[string]any{"id": l["id"], "action": action})
	}
	confirmed := map[string]any{"version": linked["version"], "choices": choices}
	for k, v := range body {
		confirmed[k] = v
	}
	a.ok("PUT", "/api/attribute/"+id, confirmed)
}

var toUuid = map[string]any{"name_db": "id", "type": "uuid", "primary_key": true}

// Смена типа PK при ссылках (TASK п. 3, №15, №24): без выбора — список с итоговым PK и
// предупреждением, ничего не записано; Rename — user_uuid типа uuid.
func TestPkEditLinked(t *testing.T) {
	dir := t.TempDir()
	a, _ := userProfile(t, dir)
	profile := filepath.Join(dir, "shop/entity/profile.go")
	before := readFile(t, profile)
	pkId := attributeNamed(a, "user", "id")["id"].(string)

	linked := pkLinked(a, pkId, toUuid)
	require.NotNil(t, linked)
	rows := linkedRows(t, map[string]any{"linked": linked})
	require.Len(t, rows, 2)
	assert.Equal(t, "uuid", rows["user.id"]["new_name"])
	assert.Equal(t, "rename", rows["user.id"]["default"])
	assert.Equal(t, "user_uuid", rows["profile.user_id"]["new_name"])
	assert.Equal(t, "uuid", linked["pk_name"])
	assert.Equal(t, "uuid", linked["pk_type"])
	assert.Equal(t, float64(1), linked["recreated"])
	assert.Equal(t, true, linked["not_null"])
	assert.Equal(t, before, readFile(t, profile))
	assert.Equal(t, false, attributeNamed(a, "user", "id")["draft"])

	code, out := pkEditWith(a, pkId, toUuid, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	col := attributeNamed(a, "profile", "user_uuid")
	require.NotNil(t, col)
	assert.Equal(t, "uuid", col["fk_type"])
	assert.Contains(t, readFile(t, profile), "fk=user|uuid")
	goServiceBuild(t, filepath.Join(dir, "shop"))
}

// Таблица из текущей миграции: предупреждения нет, выбор имён остаётся (№15).
func TestPkEditNewTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	profileId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": profileId, "name": "profile"})
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})

	linked := pkLinked(a, attributeNamed(a, "user", "id")["id"].(string), toUuid)
	require.NotNil(t, linked)
	assert.Len(t, list(linked["links"]), 2)
	assert.Equal(t, float64(0), linked["recreated"])
}

// Предупреждение — только если тип меняет эта правка: имя PK после смены типа в той же миграции
// его не возвращает (UX §3).
func TestPkRenameAfterTypeChange(t *testing.T) {
	dir := t.TempDir()
	a, _ := userProfile(t, dir)
	pkId := attributeNamed(a, "user", "id")["id"].(string)
	code, out := pkEditWith(a, pkId, toUuid, map[string]string{"profile.user_id": "keep"})
	require.Equal(t, http.StatusOK, code, "%v", out)

	out = a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "key", "type": "uuid", "primary_key": true})
	assert.Nil(t, out["linked"], "имён по списку нет, тип прежний — сохранено сразу")
	assert.NotNil(t, attributeNamed(a, "user", "key"))
}

// Имена ссылок ручные или ссылок нет — в списке только сам PK.
func TestPkEditManualAndNoRefs(t *testing.T) {
	dir := t.TempDir()
	a, serviceId := userProfile(t, dir)
	profileId := entityIdNamed(a, "profile")
	ownerId := attributeNamed(a, "profile", "user_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+ownerId, map[string]any{"name_db": "owner", "type": "fk", "fk_table": "user"})
	require.NotNil(t, attributeNamed(a, "profile", "owner"), profileId)

	linked := pkLinked(a, attributeNamed(a, "user", "id")["id"].(string), toUuid)
	require.NotNil(t, linked)
	assert.Len(t, list(linked["links"]), 1)
	assert.Equal(t, float64(1), linked["recreated"])

	tagId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": tagId, "name": "tag"})
	tagPk := attributeNamed(a, "tag", "id")["id"].(string)
	linked = pkLinked(a, tagPk, toUuid)
	require.NotNil(t, linked)
	assert.Len(t, list(linked["links"]), 1)
	assert.Equal(t, float64(0), linked["recreated"])
	code, out := pkEditWith(a, tagPk, toUuid, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NotNil(t, attributeNamed(a, "tag", "uuid"))
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/tag.go")), "uuid.UUID")
}

// Р1 (№29): черновик правки PK со ссылками после освобождения имени сам не записывается:
// int→uuid — ошибка type, только имя — ошибка name_db; файл прежний.
func TestPkEditDeferred(t *testing.T) {
	cases := map[string]struct {
		typ, field, message string
	}{
		"тип": {"uuid", "type", "Linked columns need confirmation: switch the type back, then choose it again."},
		"имя": {"int", "name_db", confirmLinked},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a, _ := userProfile(t, dir)
			keyId := uuid.New().String()
			a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "user"), map[string]any{"id": keyId, "name_db": "key", "type": "text"})
			pkId := attributeNamed(a, "user", "id")["id"].(string)
			profile := filepath.Join(dir, "shop/entity/profile.go")
			before := readFile(t, profile)

			out := a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "key", "type": c.typ, "primary_key": true})
			require.NotEmpty(t, errorsOf(out))
			a.ok("PUT", "/api/attribute/"+keyId, map[string]any{"name_db": "other", "type": "text"})

			assert.Equal(t, before, readFile(t, profile))
			pk := attributeById(a, "user", pkId)
			assert.Equal(t, true, pk["draft"])
			assert.Contains(t, errorsOf(pk), c.field+": "+c.message)
			assert.Equal(t, true, byName(t, list(pk["errors"]), "name", c.field)["confirm"])
		})
	}
}

// PK незаписанной таблицы: список без предупреждения, меняются только черновики.
func TestPkEditDraftTable(t *testing.T) {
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
	pkId := attributeNamed(a, "user", "id")["id"].(string)

	linked := pkLinked(a, pkId, toUuid)
	require.NotNil(t, linked)
	assert.Equal(t, float64(0), linked["recreated"])
	code, out := pkEditWith(a, pkId, toUuid, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, "user_uuid", attributeById(a, "profile", colId)["name_db"])
	assert.Equal(t, "uuid", attributeById(a, "user", pkId)["type"])
}

// pkKeepOwn — PUT колонки id с Keep у самого PK: строк ссылок в выборе нет.
func pkKeepOwn(a *api, id string, body map[string]any) {
	a.t.Helper()
	linked := pkLinked(a, id, body)
	require.NotNil(a.t, linked)
	confirmed := map[string]any{"version": linked["version"], "choices": []map[string]any{{"id": id, "action": "keep"}}}
	for k, v := range body {
		confirmed[k] = v
	}
	out := a.ok("PUT", "/api/attribute/"+id, confirmed)
	require.Nil(a.t, out["linked"])
	require.Empty(a.t, errorsOf(out))
}

// Keep у самого PK: тип меняется, имена PK и ссылок прежние.
func TestPkEditKeepOwnName(t *testing.T) {
	dir := t.TempDir()
	a, _ := userProfile(t, dir)
	pkId := attributeNamed(a, "user", "id")["id"].(string)
	pkKeepOwn(a, pkId, toUuid)

	pk := attributeNamed(a, "user", "id")
	assert.Equal(t, "uuid", pk["type"])
	assert.Equal(t, "gen_random_uuid()", pk["default"])
	assert.Equal(t, "uuid", attributeNamed(a, "profile", "user_id")["fk_type"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/profile.go")), "fk=user|id")
	goServiceBuild(t, filepath.Join(dir, "shop"))
}

// Keep у PK незаписанной таблицы: имя прежнее и в черновике, и после записи.
func TestPkEditDraftKeepOwnName(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId := newShopService(t, a)
	entityId, pkId := newDraftTable(a, serviceId)
	pkKeepOwn(a, pkId, toUuid)

	pk := list(entitiesOf(a, serviceId)[0]["attributes"])[0]
	assert.Equal(t, "id", pk["name_db"])
	assert.Equal(t, "uuid", pk["type"])
	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "product"})
	assert.Equal(t, "uuid", attributeNamed(a, "product", "id")["type"])
}
