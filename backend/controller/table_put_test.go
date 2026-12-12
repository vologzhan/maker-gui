package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newShopService — записанный сервис shop без узлов.
func newShopService(t *testing.T, a *api) string {
	id := uuid.New().String()
	assert.Equal(t, noErrors, a.ok("POST", "/api/service", map[string]any{"id": id, "name": "shop"}))
	return id
}

// strictErrors — ошибки строгого создания (модалка): ответ 400.
func strictErrors(a *api, method, path string, body any) []string {
	a.t.Helper()
	code, out := a.do(method, path, body)
	require.Equal(a.t, http.StatusBadRequest, code, "%v", out)
	return errorsOf(out)
}

func errorsOf(out map[string]any) []string {
	texts := []string{}
	for _, e := range list(out["errors"]) {
		texts = append(texts, e["name"].(string)+": "+e["message"].(string))
	}
	return texts
}

// Колонка таблицы-черновика — черновик (FAQ 7); имя таблицы записывает обе, миграция содержит обе.
func TestColumnOfDraftTableWrittenWithTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := newShopService(t, a)

	entityId := uuid.New().String()
	out := a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "", "draft": true})
	assert.Equal(t, []string{"name: required"}, errorsOf(out))
	colId := uuid.New().String()
	out = a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": colId, "name_db": "title", "type": "text"})
	assert.Equal(t, []string{}, errorsOf(out))
	cols := list(entitiesOf(a, serviceId)[0]["attributes"])
	require.Len(t, cols, 2, "у черновика таблицы сразу есть строка PK")
	assert.Equal(t, "id", cols[0]["name_db"])
	assert.Equal(t, true, cols[0]["primary_key"])
	assert.Equal(t, true, cols[0]["pk_row"])
	assert.Equal(t, []any{}, cols[0]["errors"])
	assert.Equal(t, true, cols[1]["draft"])

	out = a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "product"})
	assert.Equal(t, []string{}, errorsOf(out))
	file := readFile(t, filepath.Join(dir, "shop/entity/product.go"))
	assert.Contains(t, file, "Title")
	up := currentMigrationUp(a)
	assert.Contains(t, up, "product")
	assert.Contains(t, up, "title")
	assert.Equal(t, false, attributeNamed(a, "product", "title")["draft"])
	assert.Equal(t, colId, attributeNamed(a, "product", "title")["id"])
	assert.Equal(t, cols[0]["id"], attributeNamed(a, "product", "id")["id"])
	assert.Equal(t, false, attributeNamed(a, "product", "id")["draft"])
	assert.Len(t, list(entityNamed(a, "product")["attributes"]), 2)
}

// newDraftTable — черновик таблицы без имени; возвращает id таблицы и её строки PK.
func newDraftTable(a *api, serviceId string) (string, string) {
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "", "draft": true})
	return entityId, list(entitiesOf(a, serviceId)[0]["attributes"])[0]["id"].(string)
}

// Правки строки PK черновика: смена типа меняет имя и default, как у записанной; таблица пишется с ними.
func TestDraftTablePkEdit(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId := newShopService(t, a)
	entityId, pkId := newDraftTable(a, serviceId)

	out := a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	assert.Equal(t, []string{}, errorsOf(out))
	pk := list(entitiesOf(a, serviceId)[0]["attributes"])[0]
	assert.Equal(t, "uuid", pk["name_db"])
	assert.Equal(t, "gen_random_uuid()", pk["default"])
	code, _ := a.do("DELETE", "/api/attribute/"+pkId, nil)
	assert.Equal(t, http.StatusConflict, code)
	out = a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "uuid", "type": "uuid", "primary_key": false})
	assert.Equal(t, []string{"primary_key: flag can not be changed"}, errorsOf(out))
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "uuid", "type": "uuid", "primary_key": true})

	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "product"})
	pk = attributeNamed(a, "product", "uuid")
	assert.Equal(t, pkId, pk["id"])
	assert.Equal(t, false, pk["draft"])
	assert.Equal(t, "gen_random_uuid()", pk["default"])
	assert.Len(t, list(entityNamed(a, "product")["attributes"]), 1)
}

// Ошибочная строка PK не мешает записи таблицы: она пишется с PK по умолчанию, правка остаётся черновиком.
func TestDraftTableInvalidPk(t *testing.T) {
	a := newAPI(t, t.TempDir())
	entityId, pkId := newDraftTable(a, newShopService(t, a))
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "", "type": "int", "primary_key": true})
	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": "product"})

	attrs := list(entityNamed(a, "product")["attributes"])
	require.Len(t, attrs, 1)
	assert.Equal(t, pkId, attrs[0]["id"])
	assert.Equal(t, true, attrs[0]["draft"])
	assert.Contains(t, currentMigrationUp(a), "id serial")

	out := a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "code", "type": "int", "primary_key": true})
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Equal(t, false, attributeNamed(a, "product", "code")["draft"])
}

// PK связки не выключается — ни незаписанной, ни записанной; файл не меняется.
func TestLinkTablePkNotDisabled(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := newShopService(t, a)
	tagId, _ := newDraftTable(a, serviceId)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post_tag", "link_tables": []string{"post", tagId}})
	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
	disable := func() []string {
		return errorsOf(a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": false}))
	}
	assert.Equal(t, []string{"primary_key: flag can not be changed"}, disable())
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": true})
	a.ok("PUT", "/api/entity/"+tagId, map[string]any{"name": "tag"})

	file := filepath.Join(dir, "shop/entity/post-tag.go")
	before := readFile(t, file)
	assert.Equal(t, []string{"primary_key: flag can not be changed"}, disable())
	assert.Equal(t, before, readFile(t, file))
}

// Колонка id в таблице-черновике — ошибка поля name_db, а не 500 (Р3); пустое имя — required (FAQ 9).
func TestDraftTableColumnErrors(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId := newShopService(t, a)
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "", "draft": true})

	out := a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "id", "type": "int"})
	assert.Equal(t, []string{"name_db: column 'id' already exists"}, errorsOf(out))
	out = a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "int"})
	assert.Equal(t, []string{"name_db: required"}, errorsOf(out))
}

// FK-колонка-черновик на таблицу-черновик: после записи цели ссылка переведена в имя, черновик
// колонки переживает перечитывание и записывается (FAQ 15).
func TestFkDraftToDraftTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := newShopService(t, a)
	postId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": postId, "name": "post"})
	authorId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": authorId, "name": "", "draft": true})

	colId := uuid.New().String()
	fk := map[string]any{"id": colId, "name_db": "", "type": "fk", "fk_table": authorId}
	out := a.ok("POST", "/api/attribute/entity/"+postId, fk)
	assert.ElementsMatch(t, []string{"name_db: required", "fk_table: table '" + authorId + "' is not saved"}, errorsOf(out))

	a.ok("PUT", "/api/entity/"+authorId, map[string]any{"name": "author"})
	a.ok("POST", "/api/service/reload", nil)
	col := list(entityNamed(a, "post")["attributes"])[1]
	assert.Equal(t, "author", col["fk_table"])
	assert.Equal(t, []any{map[string]any{"name": "name_db", "message": "required"}}, col["errors"])

	out = a.ok("PUT", "/api/attribute/"+colId, map[string]any{"name_db": "author_id", "type": "fk", "fk_table": "author"})
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "fk=author|id")
}

// Ошибка писателя (FK на таблицу без одиночного PK) — WriteErrors, файл не меняется; следующее
// изменение находит колонку по тому же id.
func TestColumnWriteErrorKeepsId(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	compositePk(t, a, dir)

	xId := entityIdNamed(a, "x")
	colId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+xId, map[string]any{"id": colId, "name_db": "note", "type": "text"})
	file := filepath.Join(dir, "shop/entity/x.go")
	before := readFile(t, file)

	out := a.ok("PUT", "/api/attribute/"+colId, map[string]any{"name_db": "note", "type": "fk", "fk_table": "post_tag"})
	assert.Equal(t, []string{"fk_table: table 'post_tag' has no single primary key"}, errorsOf(out))
	assert.Equal(t, before, readFile(t, file))
	col := attributeNamed(a, "x", "note")
	assert.Equal(t, true, col["draft"])
	assert.Equal(t, []any{map[string]any{"name": "fk_table", "message": "table 'post_tag' has no single primary key"}}, col["errors"])

	code, out := a.do("PUT", "/api/attribute/"+colId, map[string]any{"name_db": "post_id", "type": "fk", "fk_table": "post"})
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Contains(t, readFile(t, file), "fk=post|id")
	assert.Equal(t, colId, attributeNamed(a, "x", "post_id")["id"])
}

// Строгое создание связки с целью-черновиком — не отказ: связка — черновик, пишется после цели (FAQ 25.2).
func TestStrictM2mToDraftTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := newShopService(t, a)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post"})
	tagId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": tagId, "name": "", "draft": true})

	linkId := uuid.New().String()
	out := a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "post_tag", "link_tables": []string{"post", tagId}})
	assert.Equal(t, []string{"link_tables[1]: table '" + tagId + "' is not saved"}, errorsOf(out))
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/post-tag.go"))

	code, out := a.do("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post", "link_tables": []string{}})
	assert.Equal(t, http.StatusBadRequest, code, "имя занято — строгое создание отказывает")
	assert.Equal(t, []string{"name: table 'post' already exists"}, errorsOf(out))

	a.ok("PUT", "/api/entity/"+tagId, map[string]any{"name": "tag"})
	src := readFile(t, filepath.Join(dir, "shop/entity/post-tag.go"))
	assert.Contains(t, src, "fk=tag|id")
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
}

// Правка имени незаписанной связки без link_tables сохраняет её цели: после записи цели связка
// пишется с ними (PLAN Р2, settle_tables.go — цели у незаписанной таблицы берутся из черновика).
func TestDraftLinkKeepsTargetsOnRename(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	serviceId := newShopService(t, a)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post"})
	tagId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": tagId, "name": "", "draft": true})
	linkId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "post_tag", "link_tables": []string{"post", tagId}})

	a.ok("PUT", "/api/entity/"+linkId, map[string]any{"name": "post_tags", "m2m": true})
	a.ok("PUT", "/api/entity/"+tagId, map[string]any{"name": "tag"})

	src := readFile(t, filepath.Join(dir, "shop/entity/post-tags.go"))
	assert.Contains(t, src, "fk=tag|id")
	assert.Equal(t, true, entityNamed(a, "post_tags")["m2m"])
}
