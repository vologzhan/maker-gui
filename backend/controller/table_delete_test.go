package controller_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// linkedRows — строки linked ответа: текст → строка.
func linkedRows(t *testing.T, out map[string]any) map[string]map[string]any {
	t.Helper()
	linked, ok := out["linked"].(map[string]any)
	require.True(t, ok, "linked в ответе: %v", out)
	rows := map[string]map[string]any{}
	for _, l := range list(linked["links"]) {
		rows[l["text"].(string)] = l
	}
	return rows
}

// deleteWith — DELETE таблицы с выбором actions (текст строки → действие) по списку из preview.
func deleteWith(a *api, id string, actions map[string]string) (int, map[string]any) {
	return deleteLinked(a, "/api/entity/"+id, actions)
}

// deleteLinked — DELETE path с выбором actions (текст строки → действие) по списку из preview.
func deleteLinked(a *api, path string, actions map[string]string) (int, map[string]any) {
	a.t.Helper()
	preview := a.ok("DELETE", path, map[string]any{"preview": true})
	linked := preview["linked"].(map[string]any)
	choices := []map[string]any{}
	for _, l := range list(linked["links"]) {
		if action, ok := actions[l["text"].(string)]; ok {
			choices = append(choices, map[string]any{"id": l["id"], "action": action})
		}
	}

	return a.do("DELETE", path, map[string]any{"version": linked["version"], "choices": choices})
}

// userPost — сервис shop с таблицами user и post.user_id; миграция с ними применена (перечитывание).
func userPost(t *testing.T, dir string) *api {
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	postId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": postId, "name": "post"})
	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})
	a.ok("POST", "/api/service/reload", nil)
	return a
}

// Удаление таблицы, на которую ссылаются (TASK п. 4, №1, №5, №20): без выбора — список и
// ничего не записано; Unlink — таблица удалена, колонка осталась без цели.
func TestDeleteReferencedTable(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	post := filepath.Join(dir, "shop/entity/post.go")
	before := readFile(t, post)
	userId := entityIdNamed(a, "user")

	out := a.ok("DELETE", "/api/entity/"+userId, map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Len(t, rows, 1)
	assert.Equal(t, "unlink", rows["post.user_id"]["default"])
	assert.Equal(t, []any{"unlink", "delete"}, rows["post.user_id"]["actions"])
	assert.Equal(t, before, readFile(t, post))
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))

	out = a.ok("DELETE", "/api/entity/"+userId, nil)
	assert.Len(t, linkedRows(t, out), 1, "без выбора — снова список")
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))

	code, out := deleteWith(a, userId, map[string]string{"post.user_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/user.go"))
	src := readFile(t, post)
	assert.Contains(t, src, "maker:type_db=integer\n")
	assert.NotContains(t, src, "fk=")
	col := attributeNamed(a, "post", "user_id")
	assert.Equal(t, "fk", col["type"])
	assert.Equal(t, "", col["fk_table"])
	assert.Equal(t, []any{map[string]any{"name": "fk_table", "message": "required"}}, col["errors"])
	up := currentMigrationUp(a)
	assert.Contains(t, up, "DROP CONSTRAINT post_user_id_fkey")
	assert.Contains(t, up, "DROP TABLE")
	assert.NotContains(t, up, "DROP COLUMN")

	b := newAPI(t, dir)
	col = attributeNamed(b, "post", "user_id")
	assert.Equal(t, "int", col["type"])
	assert.Equal(t, []any{}, col["errors"])
}

// Delete column — колонка удаляется вместе с таблицей.
func TestDeleteReferencedTableDeleteColumn(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	code, out := deleteWith(a, entityIdNamed(a, "user"), map[string]string{"post.user_id": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/user.go"))
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "user_id")
}

// Устаревшая version и неполный выбор — новый список, ничего не записано (№20).
func TestDeleteReferencedTableStale(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	userId := entityIdNamed(a, "user")
	colId := attributeNamed(a, "post", "user_id")["id"]

	out := a.ok("DELETE", "/api/entity/"+userId, map[string]any{"version": "stale", "choices": []any{map[string]any{"id": colId, "action": "unlink"}}})
	assert.Len(t, linkedRows(t, out), 1)
	out = a.ok("DELETE", "/api/entity/"+userId, map[string]any{"version": out["linked"].(map[string]any)["version"], "choices": []any{}})
	assert.Len(t, linkedRows(t, out), 1)
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))
}

// Файл изменён на диске — ничего не записано (409).
func TestDeleteReferencedTableChangedOnDisk(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	userId := entityIdNamed(a, "user")
	preview := a.ok("DELETE", "/api/entity/"+userId, map[string]any{"preview": true})
	linked := preview["linked"].(map[string]any)
	post := filepath.Join(dir, "shop/entity/post.go")
	require.NoError(t, os.WriteFile(post, []byte(readFile(t, post)+"\n// edited\n"), 0o644))
	edited := readFile(t, post)

	code, _ := a.do("DELETE", "/api/entity/"+userId, map[string]any{"version": linked["version"], "choices": []any{
		map[string]any{"id": list(linked["links"])[0]["id"], "action": "unlink"},
	}})
	assert.Equal(t, http.StatusConflict, code)
	assert.Equal(t, edited, readFile(t, post))
	assert.FileExists(t, filepath.Join(dir, "shop/entity/user.go"))
}

// Связка при удалении цели (№2, №6): Delete удаляет связку; Unlink оставляет её, колонка без
// цели, после выбора новой таблицы связка восстанавливается (PK включён и выключен).
func TestDeleteLinkTarget(t *testing.T) {
	for _, pkOff := range []bool{false, true} {
		t.Run(map[bool]string{false: "PK включён", true: "PK выключен"}[pkOff], func(t *testing.T) {
			dir := t.TempDir()
			a := newPostTag(t, dir)
			if pkOff {
				pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
				a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": false})
			}
			code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"post_tag": "unlink"})
			require.Equal(t, http.StatusOK, code, "%v", out)
			assert.NoFileExists(t, filepath.Join(dir, "shop/entity/post.go"))
			link := filepath.Join(dir, "shop/entity/post-tag.go")
			assert.NotContains(t, readFile(t, link), "fk=post")
			assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/tag.go")), "m2m:")
			col := attributeNamed(a, "post_tag", "post_id")
			assert.Equal(t, "fk", col["type"])
			assert.Equal(t, pkOff, col["primary_key"])
			if pkOff {
				assert.Contains(t, currentMigrationUp(a), "PRIMARY KEY (post_id,tag_id)")
			}

			out = a.ok("PUT", "/api/attribute/"+col["id"].(string), map[string]any{"name_db": "post_id", "type": "fk", "fk_table": "x", "primary_key": pkOff})
			assert.Equal(t, []string{}, errorsOf(out))
			assert.Equal(t, true, attributeNamed(a, "post_tag", "post_id")["link"])
			assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/tag.go")), "m2m:post_tag,")
		})
	}

	dir := t.TempDir()
	a := newPostTag(t, dir)
	code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"post_tag": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/post-tag.go"))
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/post.go"))
	assert.FileExists(t, filepath.Join(dir, "shop/entity/tag.go"))
}

// Сервис собирается после удаления таблиц с Unlink и Delete (связка, обычная FK, PK выключен).
func TestGoServiceBuildsAfterLinkedDelete(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает сгенерированный сервис")
	}
	dir := t.TempDir()
	a := newPostTag(t, dir)
	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": false})
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "x"), map[string]any{"id": uuid.New().String(), "name_db": "tag_id", "type": "fk", "fk_table": "tag"})
	svc := filepath.Join(dir, "shop")

	code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"post_tag": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	goServiceBuild(t, svc)
	code, out = deleteWith(a, entityIdNamed(a, "tag"), map[string]string{"post_tag": "delete", "x.tag_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	goServiceBuild(t, svc)
}

// Ссылка таблицы на себя списка не даёт: удаление без выбора.
func TestDeleteSelfReferencedTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	categoryId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": categoryId, "name": "category"})
	a.ok("POST", "/api/attribute/entity/"+categoryId, map[string]any{"id": uuid.New().String(), "name_db": "parent_id", "type": "fk", "fk_table": "category"})

	out := a.ok("DELETE", "/api/entity/"+categoryId, map[string]any{"preview": true})
	assert.Empty(t, linkedRows(t, out))
	assert.Nil(t, a.ok("DELETE", "/api/entity/"+categoryId, nil)["linked"])
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/category.go"))
}

// draftColumn — колонка-черновик name таблицы table с FK на fkTable: имя занято записанной
// колонкой main_post, поэтому колонка остаётся черновиком.
func draftColumn(a *api, table, name, fkTable string) string {
	a.t.Helper()
	id := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, table), map[string]any{"id": id, "name_db": name, "type": "fk", "fk_table": fkTable})
	return id
}

// userPostReport — userPost и записанная таблица report с колонкой main_post (text).
func userPostReport(t *testing.T, dir string) *api {
	a := userPost(t, dir)
	serviceId := services(a)[0]["id"].(string)
	reportId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": reportId, "name": "report"})
	a.ok("POST", "/api/attribute/entity/"+reportId, map[string]any{"id": uuid.New().String(), "name_db": "main_post", "type": "text"})
	return a
}

// Черновик, ссылающийся на удаляемую таблицу, — в списке с меткой draft; Unlink снимает цель (№18).
func TestDeleteTableDraftReference(t *testing.T) {
	dir := t.TempDir()
	a := userPostReport(t, dir)
	colId := draftColumn(a, "report", "main_post", "post")
	postId := entityIdNamed(a, "post")

	out := a.ok("DELETE", "/api/entity/"+postId, map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Contains(t, rows, "report.main_post")
	assert.Equal(t, true, rows["report.main_post"]["draft"])
	assert.Equal(t, colId, rows["report.main_post"]["id"])
	assert.Equal(t, "post", attributeById(a, "report", colId)["fk_table"], "preview ничего не меняет")

	code, out := deleteWith(a, postId, map[string]string{"report.main_post": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/post.go"))
	col := attributeById(a, "report", colId)
	assert.Equal(t, "fk", col["type"])
	assert.Equal(t, "", col["fk_table"])
	assert.Contains(t, col["errors"], map[string]any{"name": "fk_table", "message": "required"})
}

// Delete column у черновика — черновик удаляется.
func TestDeleteTableDraftReferenceDelete(t *testing.T) {
	dir := t.TempDir()
	a := userPostReport(t, dir)
	colId := draftColumn(a, "report", "main_post", "post")
	code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"report.main_post": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, attributeById(a, "report", colId))
}

// На диске цель post, в черновике tag: после Unlink колонка на диске разорвана, черновик ведёт на tag.
func TestDeleteTableDraftOtherTarget(t *testing.T) {
	dir := t.TempDir()
	a := userPostReport(t, dir)
	serviceId := services(a)[0]["id"].(string)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "tag"})
	refId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "report"), map[string]any{"id": refId, "name_db": "ref_id", "type": "fk", "fk_table": "post"})
	out := a.ok("PUT", "/api/attribute/"+refId, map[string]any{"name_db": "main_post", "type": "fk", "fk_table": "tag"})
	require.NotEmpty(t, errorsOf(out), "черновик поверх записанной колонки")

	code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"report.ref_id": "unlink", "post.user_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/report.go")), "fk=post")
	col := attributeById(a, "report", refId)
	assert.Equal(t, "tag", col["fk_table"])
	assert.Equal(t, "main_post", col["name_db"])
}

// Удаление незаписанной таблицы — тем же путём: ссылающийся черновик в списке, меняются только черновики.
func TestDeleteDraftTable(t *testing.T) {
	dir := t.TempDir()
	a := userPostReport(t, dir)
	serviceId := services(a)[0]["id"].(string)
	draftId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": draftId, "name": "", "draft": true})
	colId := draftColumn(a, "report", "author_id", draftId)
	report := readFile(t, filepath.Join(dir, "shop/entity/report.go"))

	out := a.ok("DELETE", "/api/entity/"+draftId, map[string]any{"preview": true})
	require.Contains(t, linkedRows(t, out), "report.author_id")
	code, out := deleteWith(a, draftId, map[string]string{"report.author_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	col := attributeById(a, "report", colId)
	assert.Equal(t, "", col["fk_table"])
	assert.Equal(t, report, readFile(t, filepath.Join(dir, "shop/entity/report.go")))
	for _, e := range list(services(a)[0]["entities"]) {
		assert.NotEqual(t, draftId, e["id"])
	}
}

// Связка-черновик — строка-таблица с меткой draft; Delete удаляет её черновик.
func TestDeleteTableDraftLink(t *testing.T) {
	dir := t.TempDir()
	a := userPost(t, dir)
	serviceId := services(a)[0]["id"].(string)
	tagId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": tagId, "name": "", "draft": true})
	linkId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "post_tag", "link_tables": []string{"post", tagId}})

	out := a.ok("DELETE", "/api/entity/"+entityIdNamed(a, "post"), map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Contains(t, rows, "post_tag")
	assert.Equal(t, true, rows["post_tag"]["draft"])
	assert.Equal(t, "table", rows["post_tag"]["kind"])
	assert.Equal(t, "delete", rows["post_tag"]["default"])

	code, out := deleteWith(a, entityIdNamed(a, "post"), map[string]string{"post_tag": "delete", "post.user_id": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	for _, e := range list(services(a)[0]["entities"]) {
		assert.NotEqual(t, linkId, e["id"])
	}
}

// attributeById — колонка таблицы table по id из дерева; nil — такой нет.
func attributeById(a *api, table, id string) map[string]any {
	a.t.Helper()
	for _, attr := range list(entityNamed(a, table)["attributes"]) {
		if attr["id"] == id {
			return attr
		}
	}
	return nil
}

// На удаляемую таблицу ссылается только черновик записанной колонки или связки: Delete удаляет
// записанное, Unlink не трогает файлы, черновик остаётся без таблицы.
func TestDeleteTableReferencedByDraftOnly(t *testing.T) {
	cases := map[string]struct{ table, column, row, file string }{
		"колонка": {"x", "ref_id", "x.ref_id", "x.go"},
		"связка":  {"post_tag", "tag_id", "post_tag", "post-tag.go"},
	}
	for name, c := range cases {
		for _, action := range []string{"delete", "unlink"} {
			t.Run(name+" "+action, func(t *testing.T) {
				dir := t.TempDir()
				a := newPostTag(t, dir)
				serviceId := services(a)[0]["id"].(string)
				a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "x"), map[string]any{"id": uuid.New().String(), "name_db": "ref_id", "type": "fk", "fk_table": "post"})
				draftId := uuid.New().String()
				a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": draftId, "name": "", "draft": true})
				colId := attributeNamed(a, c.table, c.column)["id"].(string)
				a.ok("PUT", "/api/attribute/"+colId, map[string]any{"name_db": c.column, "type": "fk", "fk_table": draftId})
				file := filepath.Join(dir, "shop/entity", c.file)
				before := readFile(t, file)

				code, out := deleteWith(a, draftId, map[string]string{c.row: action})
				require.Equal(t, http.StatusOK, code, "%v", out)
				assert.Nil(t, out["linked"])
				switch {
				case action == "unlink":
					assert.Equal(t, before, readFile(t, file))
					assertUnlinked(t, attributeById(a, c.table, colId))
				case c.row == c.table:
					assert.NoFileExists(t, file)
				default:
					assert.NotContains(t, readFile(t, file), "ref_id")
				}
			})
		}
	}
}
