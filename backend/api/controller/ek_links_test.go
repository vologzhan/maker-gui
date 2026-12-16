package controller_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ekLinked — shop.user и crm.order с колонками EK на него names; прежние миграции зафиксированы (перечитывание).
func ekLinked(t *testing.T, dir string, names ...string) *api {
	t.Helper()
	a, orderId, _ := ekFixture(t, dir)
	for _, name := range names {
		addEk(a, orderId, name, "user")
	}
	reload(a)

	return a
}

func addEk(a *api, entityId, name, table string) string {
	a.t.Helper()
	id := uuid.New().String()
	out := a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": id, "name_db": name, "type": "ek", "ek_service": "shop", "ek_table": table, "draft": true})
	require.Empty(a.t, out["errors"])

	return id
}

func pkPath(a *api, table, name string) string {
	return "/api/attribute/" + attributeNamed(a, table, name)["id"].(string)
}

// uuidPk — PUT PK в uuid: имя id меняется вслед за типом.
func uuidPk() map[string]any {
	return map[string]any{"name_db": "id", "type": "uuid", "primary_key": true}
}

// saved — PUT с выбором записан: ни ошибок, ни нового списка.
func saved(a *api, path string, body map[string]any, actions map[string]string) {
	a.t.Helper()
	code, out := putLinked(a, path, body, actions)
	require.Equal(a.t, http.StatusOK, code, "%v", out)
	require.Empty(a.t, out["errors"])
	require.Nil(a.t, out["linked"])
}

func crmUp(a *api) string { return migrationUp(a, service(a, "crm")["id"].(string)) }

func noMigration(a *api, name string) {
	a.t.Helper()
	assert.Nil(a.t, service(a, name)["migration"], name)
}

// Смена типа PK цели (FAQ 10): колонка EK другого сервиса — в списке; после выбора там новые имя, тип,
// ссылка и миграция. Пересозданные колонки считаются по схеме их сервиса.
func TestEkFollowsPkType(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id", "owner")
	before := snapshot(t, dir)

	out := a.ok("PUT", pkPath(a, "user", "id"), uuidPk())
	rows := linkedRows(t, out)
	require.Len(t, rows, 2)
	assert.Equal(t, "shop", rows["user.id"]["service"])
	assert.Equal(t, "crm", rows["order.user_id"]["service"])
	assert.Equal(t, "user_uuid", rows["order.user_id"]["new_name"])
	assert.Equal(t, []string{"crm: order.user_id: changed", "crm: order.owner: changed"}, external(out))
	linked := out["linked"].(map[string]any)
	assert.Equal(t, float64(2), linked["recreated"])
	assert.Equal(t, true, linked["not_null"])
	assert.Equal(t, before, snapshot(t, dir))

	saved(a, pkPath(a, "user", "id"), uuidPk(), nil)
	src := readFile(t, filepath.Join(dir, "crm/entity/order.go"))
	assert.Contains(t, src, `bun:"user_uuid"`)
	assert.Contains(t, src, "ek=shop|user|uuid")
	assert.NotContains(t, src, "ek=shop|user|id")
	assert.Equal(t, "uuid", attributeNamed(a, "order", "owner")["ek_type"])
	up := crmUp(a)
	assert.Contains(t, up, "user_uuid uuid")
	assert.Contains(t, up, "owner uuid")
	assert.Contains(t, migrationUp(a, service(a, "shop")["id"].(string)), "uuid")
	goServiceBuild(t, filepath.Join(dir, "shop"))
	goServiceBuild(t, filepath.Join(dir, "crm"))
}

// PK оставляет своё имя: колонка EK тоже, но тип её меняется — об этом сказано в external.
func TestEkPkNameKept(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id")

	saved(a, pkPath(a, "user", "id"), uuidPk(), map[string]string{"user.id": "keep", "order.user_id": ""})
	col := attributeNamed(a, "order", "user_id")
	assert.Equal(t, "uuid", col["ek_type"])
	assert.Equal(t, "id", col["ek_column"])
}

// Правка PK без смены имени и типа другой сервис не трогает; новое имя без смены типа меняет имя и ссылку.
func TestEkFollowsPkName(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id", "owner")

	same := map[string]any{"name_db": "id", "type": "int", "primary_key": true}
	out := a.ok("PUT", pkPath(a, "user", "id"), same)
	assert.Nil(t, out["linked"])

	body := map[string]any{"name_db": "key", "type": "int", "primary_key": true}
	out = a.ok("PUT", pkPath(a, "user", "id"), body)
	assert.Equal(t, "user_key", linkedRows(t, out)["order.user_id"]["new_name"])
	assert.Equal(t, []string{"crm: order.owner: changed"}, external(out))
	assert.Equal(t, float64(0), out["linked"].(map[string]any)["recreated"])
	saved(a, pkPath(a, "user", "id"), body, nil)
	assert.Equal(t, "key", attributeNamed(a, "order", "user_key")["ek_column"])
	assert.Equal(t, "key", attributeNamed(a, "order", "owner")["ek_column"])
}

// Переименование таблицы (FAQ 10): Rename — новое имя колонки, Keep — только ссылка и без миграции.
func TestEkFollowsTableName(t *testing.T) {
	for action, column := range map[string]string{"rename": "account_id", "keep": "user_id"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			a := ekLinked(t, dir, "user_id")
			path := "/api/entity/" + entityIdNamed(a, "user")
			before := snapshot(t, dir)

			out := a.ok("PUT", path, map[string]any{"name": "account"})
			row := linkedRows(t, out)["order.user_id"]
			assert.Equal(t, "crm", row["service"])
			assert.Equal(t, "account_id", row["new_name"])
			assert.Empty(t, external(out))
			assert.Equal(t, before, snapshot(t, dir))

			saved(a, path, map[string]any{"name": "account"}, map[string]string{"order.user_id": action})
			col := attributeNamed(a, "order", column)
			require.NotNil(t, col)
			assert.Equal(t, "account", col["ek_table"])
			assert.Contains(t, readFile(t, filepath.Join(dir, "crm/entity/order.go")), "ek=shop|account|id")
			if action == "keep" {
				noMigration(a, "crm")
				return
			}
			assert.Contains(t, crmUp(a), "RENAME COLUMN user_id TO account_id")
		})
	}
}

// EK с ручным именем: выбирать нечего, но окно есть — в нём только external; старая версия не пишет ничего.
func TestEkManualNameIsExternal(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "owner")
	path := "/api/entity/" + entityIdNamed(a, "user")
	before := snapshot(t, dir)

	out := a.ok("PUT", path, map[string]any{"name": "account"})
	assert.Empty(t, linkedRows(t, out))
	assert.Equal(t, []string{"crm: order.owner: changed"}, external(out))

	out = a.ok("PUT", path, map[string]any{"name": "account", "version": "old", "choices": []any{}})
	assert.NotNil(t, out["linked"])
	assert.Equal(t, before, snapshot(t, dir))

	saved(a, path, map[string]any{"name": "account"}, nil)
	assert.Equal(t, "account", attributeNamed(a, "order", "owner")["ek_table"])
	noMigration(a, "crm")
}

// Имя связки следует за таблицей, EK другого сервиса — за связкой; имена чужих таблиц имя связки не занимают.
func TestEkFollowsLinkTable(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	crmId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": crmId, "name": "crm", "template": "go"})
	otherId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+crmId, map[string]any{"id": otherId, "name": "article_tag"})
	addEk(a, otherId, "post_tag_id", "post_tag")
	addEk(a, otherId, "owner", "post_tag")
	path := "/api/entity/" + entityIdNamed(a, "post")

	out := a.ok("PUT", path, map[string]any{"name": "article"})
	rows := linkedRows(t, out)
	assert.Equal(t, "article_tag", rows["post_tag"]["new_name"])
	assert.Equal(t, "article_tag_id", rows["article_tag.post_tag_id"]["new_name"])
	assert.Equal(t, []string{"crm: article_tag.owner: changed"}, external(out))
	note := list(out["linked"].(map[string]any)["external"])[0]
	assert.Equal(t, []any{rows["post_tag"]["id"]}, note["causes"])

	saved(a, path, map[string]any{"name": "article"}, map[string]string{"post_tag": "keep", "article_tag.post_tag_id": ""})
	assert.Equal(t, "post_tag", attributeNamed(a, "article_tag", "owner")["ek_table"])
}

// Расхождение, которое было до правки, остаётся: за целью следуют только EK, чья цель изменилась.
func TestEkStaleStays(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id")
	a.ok("POST", "/api/entity/service/"+service(a, "shop")["id"].(string), map[string]any{"id": uuid.New().String(), "name": "product"})
	addEk(a, entityIdNamed(a, "order"), "product_id", "product")
	order := filepath.Join(dir, "crm/entity/order.go")
	replaceInFile(t, order, "ek=shop|user|id", "ek=shop|user|old")
	reload(a)

	saved(a, "/api/entity/"+entityIdNamed(a, "product"), map[string]any{"name": "item"}, nil)
	assert.Contains(t, readFile(t, order), "ek=shop|user|old")
	assert.Contains(t, readFile(t, order), "ek=shop|item|id")
}

// Удаление таблицы — цели EK (FAQ 12): Unlink — обычная колонка того же типа без миграции, Delete — колонки нет.
func TestEkTargetDeleted(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id", "owner")
	before := snapshot(t, dir)
	out := a.ok("DELETE", "/api/entity/"+entityIdNamed(a, "user"), map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Len(t, rows, 2)
	assert.Equal(t, "crm", rows["order.user_id"]["service"])
	assert.Equal(t, []any{"unlink", "delete"}, rows["order.user_id"]["actions"])
	assert.Equal(t, before, snapshot(t, dir))

	code, out := deleteWith(a, entityIdNamed(a, "user"), map[string]string{"order.user_id": "unlink", "order.owner": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.NoFileExists(t, filepath.Join(dir, "shop/entity/user.go"))
	col := attributeNamed(a, "order", "user_id")
	assert.Equal(t, "int", col["type"])
	assert.Empty(t, col["ek_table"])
	src := readFile(t, filepath.Join(dir, "crm/entity/order.go"))
	assert.NotContains(t, src, "owner")
	assert.NotContains(t, src, "ek=")
	up := crmUp(a)
	assert.Contains(t, up, "DROP COLUMN owner")
	assert.NotContains(t, up, "user_id")
	goServiceBuild(t, filepath.Join(dir, "crm"))
}

// Миграция сервиса с EK продолжает уже начатую; колонка из неё же не пересоздаётся.
func TestEkContinuesMigration(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir)
	addEk(a, entityIdNamed(a, "order"), "user_id", "user")
	files := migrationFiles(t, dir, "crm")

	out := a.ok("PUT", pkPath(a, "user", "id"), uuidPk())
	assert.Equal(t, float64(0), out["linked"].(map[string]any)["recreated"])
	saved(a, pkPath(a, "user", "id"), uuidPk(), nil)
	assert.Equal(t, files, migrationFiles(t, dir, "crm"))
	up := crmUp(a)
	assert.Contains(t, up, "user_uuid uuid")
	assert.NotContains(t, up, "user_id")
}

// Файл сервиса с EK изменён на диске — не записан ни один сервис (FAQ 36).
func TestEkServiceChangedOnDisk(t *testing.T) {
	for name, edit := range map[string]func(a *api) (int, map[string]any){
		"rename": func(a *api) (int, map[string]any) {
			return putLinked(a, "/api/entity/"+entityIdNamed(a, "user"), map[string]any{"name": "account"}, nil)
		},
		"pk": func(a *api) (int, map[string]any) { return putLinked(a, pkPath(a, "user", "id"), uuidPk(), nil) },
		"delete": func(a *api) (int, map[string]any) {
			return deleteWith(a, entityIdNamed(a, "user"), map[string]string{"order.user_id": "unlink"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a := ekLinked(t, dir, "user_id")
			order := filepath.Join(dir, "crm/entity/order.go")
			require.NotNil(t, entityNamed(a, "order"), "файл прочитан до правки на диске")
			require.NoError(t, os.WriteFile(order, []byte(readFile(t, order)+"\n// вручную\n"), 0o644))
			before := snapshot(t, dir)

			code, out := edit(a)
			assert.GreaterOrEqual(t, code, http.StatusBadRequest)
			assert.Contains(t, fmt.Sprint(out), "changed")
			assert.Equal(t, before, snapshot(t, dir))
			noMigration(a, "shop")
			noMigration(a, "crm")
			assert.NotNil(t, entityNamed(a, "user"), "исходники перечитаны")
		})
	}
}

// Черновики EK следуют за переименованием (имя — по выбору, ссылка — всегда) и разрывом, как черновики FK.
// Одноимённая таблица своего сервиса и ссылки на неё не меняются.
func TestEkDraftsFollow(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir)
	crmId := service(a, "crm")["id"].(string)
	a.ok("POST", "/api/entity/service/"+crmId, map[string]any{"id": uuid.New().String(), "name": "user"})
	draftTable := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+crmId, map[string]any{"id": draftTable, "name": "", "draft": true})
	draft := func(body map[string]any) string {
		id := uuid.New().String()
		body["id"], body["draft"] = id, true
		a.ok("POST", "/api/attribute/entity/"+draftTable, body)
		return id
	}
	auto := draft(map[string]any{"name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user"})
	manual := draft(map[string]any{"name_db": "owner", "type": "ek", "ek_service": "shop", "ek_table": "user"})
	own := draft(map[string]any{"name_db": "own", "type": "fk", "fk_table": "user"})
	column := func(id string) map[string]any {
		for _, e := range entitiesOf(a, service(a, "crm")["id"].(string)) {
			for _, c := range list(e["attributes"]) {
				if c["id"] == id {
					return c
				}
			}
		}
		return nil
	}
	userId := func() string {
		for _, e := range entitiesOf(a, service(a, "shop")["id"].(string)) {
			return e["id"].(string)
		}
		return ""
	}

	out := a.ok("PUT", "/api/entity/"+userId(), map[string]any{"name": "account"})
	require.Len(t, linkedRows(t, out), 1)
	assert.Empty(t, external(out), "черновик — не файл другого сервиса")
	saved(a, "/api/entity/"+userId(), map[string]any{"name": "account"}, nil)
	assert.Equal(t, "account_id", column(auto)["name_db"])
	assert.Equal(t, "account", column(auto)["ek_table"])
	assert.Equal(t, "owner", column(manual)["name_db"])
	assert.Equal(t, "account", column(manual)["ek_table"])
	assert.Equal(t, "user", column(own)["fk_table"])

	code, out := deleteLinked(a, "/api/entity/"+userId(), map[string]string{".account_id": "unlink", ".owner": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, "int", column(auto)["type"])
	assert.Empty(t, column(auto)["ek_table"])
	assert.Nil(t, column(manual))
	assert.Equal(t, "fk", column(own)["type"])
}

// Черновик переименования, который записался бы в чужой сервис сам, ждёт выбора с confirm; PUT тех же
// значений возвращает список, с выбором — пишет оба сервиса.
func TestEkDraftRenameWaitsForConfirm(t *testing.T) {
	for column, renamed := range map[string]string{"owner": "owner", "user_id": "account_id"} {
		t.Run(column, func(t *testing.T) {
			a := ekLinked(t, t.TempDir(), column)
			shopId := service(a, "shop")["id"].(string)
			otherId := uuid.New().String()
			a.ok("POST", "/api/entity/service/"+shopId, map[string]any{"id": otherId, "name": "account"})
			userId := entityIdNamed(a, "user")
			a.ok("PUT", "/api/entity/"+userId, map[string]any{"name": "account"})
			a.ok("PUT", "/api/entity/"+otherId, map[string]any{"name": "bill"})

			errs := list(byName(t, entitiesOf(a, shopId), "id", userId)["errors"])
			require.Len(t, errs, 1)
			assert.Equal(t, "name", errs[0]["name"])
			assert.Equal(t, "Other services will change: review the changes to save.", errs[0]["message"])
			assert.Equal(t, true, errs[0]["confirm"])
			assert.Equal(t, "user", attributeNamed(a, "order", column)["ek_table"])

			saved(a, "/api/entity/"+userId, map[string]any{"name": "account"}, nil)
			assert.Equal(t, "account", attributeNamed(a, "order", renamed)["ek_table"])
		})
	}
}

// Черновик смены PK, который записался бы в чужой сервис сам, ждёт выбора с confirm у типа или имени.
func TestEkDraftPkWaitsForConfirm(t *testing.T) {
	for field, body := range map[string]map[string]any{
		"type":    {"name_db": "taken", "type": "uuid", "primary_key": true},
		"name_db": {"name_db": "taken", "type": "int", "primary_key": true},
	} {
		t.Run(field, func(t *testing.T) {
			dir := t.TempDir()
			a := ekLinked(t, dir, "owner")
			id := uuid.New().String()
			a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "user"), map[string]any{"id": id, "name_db": "taken", "type": "int"})
			pk := pkPath(a, "user", "id")
			a.ok("PUT", pk, body)
			a.ok("PUT", "/api/attribute/"+id, map[string]any{"name_db": "free", "type": "int"})

			errs := list(attributeNamed(a, "user", "taken")["errors"])
			require.Len(t, errs, 1)
			assert.Equal(t, field, errs[0]["name"])
			assert.Equal(t, "Other services will change: review the changes to save.", errs[0]["message"])
			assert.Equal(t, true, errs[0]["confirm"])
			assert.Equal(t, "id", attributeNamed(a, "order", "owner")["ek_column"])

			saved(a, pk, body, nil)
			assert.Equal(t, "taken", attributeNamed(a, "order", "owner")["ek_column"])
		})
	}
}

// Занятое имя колонки в таблице другого сервиса — следующий номер; её FK на свою одноимённую таблицу — не ссылка на цель.
func TestEkNameTakenInItsTable(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id")
	orderId := entityIdNamed(a, "order")
	a.ok("POST", "/api/entity/service/"+service(a, "crm")["id"].(string), map[string]any{"id": uuid.New().String(), "name": "user"})
	a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": uuid.New().String(), "name_db": "account_id", "type": "int"})
	a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": uuid.New().String(), "name_db": "user_fk", "type": "fk", "fk_table": "user"})
	path := "/api/entity/" + entitiesOf(a, service(a, "shop")["id"].(string))[0]["id"].(string)

	out := a.ok("PUT", path, map[string]any{"name": "account"})
	rows := linkedRows(t, out)
	require.Len(t, rows, 1)
	assert.Equal(t, "account_id_2", rows["order.user_id"]["new_name"])
	assert.Empty(t, external(out))
	saved(a, path, map[string]any{"name": "account"}, nil)
	assert.Equal(t, "user", attributeNamed(a, "order", "user_fk")["fk_table"])
}

// Колонка EK незаписанного сервиса тоже следует за целью; сервис строки — имя его черновика.
func TestEkDraftServiceFollows(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir)
	draftId, tableId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": draftId, "name": "crm", "template": "go", "draft": true})
	a.ok("POST", "/api/entity/service/"+draftId, map[string]any{"id": tableId, "name": "visit", "draft": true})
	addEkDraft := map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user", "draft": true}
	a.ok("POST", "/api/attribute/entity/"+tableId, addEkDraft)
	path := "/api/entity/" + entityIdNamed(a, "user")

	row := linkedRows(t, a.ok("PUT", path, map[string]any{"name": "account"}))["visit.user_id"]
	require.NotNil(t, row)
	assert.Equal(t, "crm", row["service"])
	assert.Equal(t, true, row["draft"])
	saved(a, path, map[string]any{"name": "account"}, nil)
	assert.Equal(t, "account", attributeNamed(a, "visit", "account_id")["ek_table"])
}

// Черновик поверх записанной EK следует за целью вместе с ней: ссылка новая, данные формы прежние.
func TestEkDraftOverWrittenFollows(t *testing.T) {
	dir := t.TempDir()
	a := ekLinked(t, dir, "user_id")
	a.ok("PUT", pkPath(a, "order", "user_id"), map[string]any{"name_db": "", "type": "ek", "ek_service": "shop", "ek_table": "user", "nullable": true})
	saved(a, "/api/entity/"+entityIdNamed(a, "user"), map[string]any{"name": "account"}, nil)

	draft := draftAttributeIn(t, a, "order")
	assert.Equal(t, "account", draft["ek_table"])
	assert.Equal(t, true, draft["nullable"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "crm/entity/order.go")), "ek=shop|account|id")
}

// Записанное имя ручное, автоимя — только в черновике: строка — о черновике, об изменении файла — external.
func TestEkDraftNameOverManual(t *testing.T) {
	a := ekLinked(t, t.TempDir(), "owner")
	// флаг PK менять нельзя: значения остаются черновиком
	a.ok("PUT", pkPath(a, "order", "owner"), map[string]any{"name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user", "primary_key": true})

	out := a.ok("PUT", "/api/entity/"+entityIdNamed(a, "user"), map[string]any{"name": "account"})
	assert.Equal(t, "account_id", linkedRows(t, out)["order.user_id"]["new_name"])
	assert.Equal(t, []string{"crm: order.owner: changed"}, external(out))
}

// EK на одноимённую таблицу третьего сервиса цель не меняет.
func TestEkOtherServiceSameTable(t *testing.T) {
	a := ekLinked(t, t.TempDir(), "user_id")
	hrId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": hrId, "name": "hr", "template": "go"})
	a.ok("POST", "/api/entity/service/"+hrId, map[string]any{"id": uuid.New().String(), "name": "user"})
	out := a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "order"), map[string]any{"id": uuid.New().String(), "name_db": "owner", "type": "ek", "ek_service": "hr", "ek_table": "user"})
	require.Empty(t, out["errors"])
	path := "/api/entity/" + entitiesOf(a, service(a, "shop")["id"].(string))[0]["id"].(string)

	out = a.ok("PUT", path, map[string]any{"name": "account"})
	assert.Len(t, linkedRows(t, out), 1)
	assert.Empty(t, external(out))
	saved(a, path, map[string]any{"name": "account"}, nil)
	assert.Equal(t, "user", attributeNamed(a, "order", "owner")["ek_table"])
}

// Цель только у черновика колонки: Unlink разрывает черновик, записанная ссылка на другой сервис цела.
func TestEkUnlinkOnlyDraft(t *testing.T) {
	a := ekLinked(t, t.TempDir())
	hrId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": hrId, "name": "hr", "template": "go"})
	a.ok("POST", "/api/entity/service/"+hrId, map[string]any{"id": uuid.New().String(), "name": "team"})
	out := a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "order"), map[string]any{"id": uuid.New().String(), "name_db": "owner", "type": "ek", "ek_service": "hr", "ek_table": "team"})
	require.Empty(t, out["errors"])
	a.ok("PUT", pkPath(a, "order", "owner"), map[string]any{"name_db": "owner", "type": "ek", "ek_service": "shop", "ek_table": "user", "primary_key": true})

	code, out := deleteWith(a, entityIdNamed(a, "user"), map[string]string{"order.owner": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.Nil(t, out["linked"])
	assert.Equal(t, "int", attributeNamed(a, "order", "owner")["type"])
	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, "ek", attributeNamed(a, "order", "owner")["saved_type"])
}

// Черновик EK на свой же сервис — ошибка, а не ссылка из другого сервиса.
func TestEkDraftToOwnService(t *testing.T) {
	a := ekLinked(t, t.TempDir())
	tableId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+service(a, "shop")["id"].(string), map[string]any{"id": tableId, "name": "", "draft": true})
	a.ok("POST", "/api/attribute/entity/"+tableId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user", "draft": true})

	out := a.ok("PUT", "/api/entity/"+entityIdNamed(a, "user"), map[string]any{"name": "account"})
	assert.Nil(t, out["linked"])
	assert.Empty(t, out["errors"])
}
