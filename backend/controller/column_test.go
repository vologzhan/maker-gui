package controller_test

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// attributeNamed — колонка таблицы по имени из GET /api/tree (перечитывание меняет id сервисов).
func attributeNamed(a *api, entity, nameDb string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] != entity {
				continue
			}
			for _, attr := range list(e["attributes"]) {
				if attr["name_db"] == nameDb {
					return attr
				}
			}
		}
	}
	a.t.Fatalf("column %s.%s not found in tree", entity, nameDb)
	return nil
}

// Новая таблица сразу имеет колонку id serial primary key; смена типа на uuid ставит default.
func TestNewTableHasIdColumn(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	file := filepath.Join(dir, "shop/entity/product.go")
	id := attributeNamed(a, "product", "id")
	assert.Equal(t, "int", id["type"])
	assert.Equal(t, true, id["primary_key"])
	assert.Contains(t, readFile(t, file), "maker:type_db=serial")

	attrId := id["id"].(string)
	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	id = attributeNamed(a, "product", "uuid") // имя по типу (id → uuid)
	assert.Equal(t, "uuid", id["type"])
	assert.Equal(t, "gen_random_uuid()", id["default"])
	assert.Contains(t, readFile(t, file), "maker:type_db=uuid,default=gen_random_uuid()")
	assert.Contains(t, readFile(t, file), "uuid.UUID")

	a.ok("PUT", "/api/attribute/"+attrId, map[string]any{"name_db": "uuid", "type": "int", "primary_key": true})
	id = attributeNamed(a, "product", "id")
	assert.Equal(t, "", id["default"], "возврат на int сбрасывает default")
	assert.Contains(t, readFile(t, file), "maker:type_db=serial\n")
}

// Длина только у string (по умолчанию 255); неизвестный type_db в файле — ошибка колонки, не 500.
func TestColumnLengthAndUnknownType(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})

	assert.NotEmpty(t, errorsOf(a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "count", "type": "int", "length": 10})), "длина только у string")

	titleId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": titleId, "name_db": "title", "type": "string", "length": 64})
	file := filepath.Join(dir, "shop/entity/product.go")
	assert.Contains(t, readFile(t, file), "maker:type_db=varchar(64)")

	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "note", "type": "string"})
	assert.Contains(t, readFile(t, file), "maker:type_db=varchar(255)")

	src := strings.Replace(readFile(t, file), "maker:type_db=varchar(64)", "maker:type_db=bigint", 1)
	require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
	// правка на диске: запись падает с ошибкой без поля, файлы перечитаны, значения — в черновике
	out := a.ok("PUT", "/api/attribute/"+titleId, map[string]any{"name_db": "title", "type": "string", "length": 64})
	require.Len(t, list(out["errors"]), 1)
	assert.Equal(t, "", list(out["errors"])[0]["name"])
	assert.Contains(t, readFile(t, file), "maker:type_db=bigint")
	title := attributeNamed(a, "product", "title")
	assert.Equal(t, true, title["draft"])
	assert.Equal(t, "string", title["type"])

	// без черновика неразобранный тип из файла — ошибка поля type (Р4)
	src = strings.Replace(readFile(t, file), "maker:type_db=varchar(255)", "maker:type_db=bigint", 1)
	require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
	a.ok("POST", "/api/service/reload", nil)
	note := attributeNamed(a, "product", "note")
	assert.Equal(t, []any{map[string]any{"name": "type", "message": "unknown type 'bigint'"}}, note["errors"])
	assert.Equal(t, "", note["type"])
}

// Unique пишется в комментарий maker (`,unique`) между default и fk, Nullable — только
// указателем в типе. Тега bun nullzero нет.
func TestColumnFlags(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "created_at", "type": "datetime", "default": "now()"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "title", "type": "string", "nullable": true, "unique": true})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "token", "type": "uuid", "default": "gen_random_uuid()", "nullable": true, "unique": true})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "owner_id", "type": "fk", "fk_table": "user", "unique": true})

	file := filepath.Join(dir, "shop/entity/product.go")
	src := readFile(t, file)
	assert.NotContains(t, src, "nullzero")
	assert.Contains(t, src, "`bun:\"id,pk\"`")
	assert.Regexp(t, "CreatedAt +time.Time +`bun:\"created_at\"` +// maker:type_db=timestamp\\(0\\),default=now\\(\\)\n", src)
	assert.Regexp(t, "Title +\\*string +`bun:\"title\"` +// maker:type_db=[^,\n]+,unique\n", src)
	assert.Regexp(t, "Token +\\*uuid.UUID +`bun:\"token\"` +// maker:type_db=uuid,default=gen_random_uuid\\(\\),unique\n", src)
	assert.Regexp(t, "OwnerId +int +`bun:\"owner_id\"` +// maker:type_db=integer,unique,fk=user\\|id\n", src)

	// после перечитывания флаги те же, правка без изменений файл не меняет
	a.ok("POST", "/api/service/reload", nil)
	title := attributeNamed(a, "product", "title")
	assert.Equal(t, true, title["nullable"])
	assert.Equal(t, true, title["unique"])
	token := attributeNamed(a, "product", "token")
	assert.Equal(t, true, token["nullable"])
	assert.Equal(t, true, token["unique"])
	owner := attributeNamed(a, "product", "owner_id")
	assert.Equal(t, true, owner["unique"])
	assert.Equal(t, "user", owner["fk_table"])
	assert.Equal(t, false, attributeNamed(a, "product", "created_at")["nullable"])
	a.ok("PUT", "/api/attribute/"+title["id"].(string), map[string]any{"name_db": "title", "type": "string", "nullable": true, "unique": true})
	assert.Equal(t, src, readFile(t, file))

	a.ok("PUT", "/api/attribute/"+title["id"].(string), map[string]any{"name_db": "title", "type": "string"})
	assert.Regexp(t, "Title +string +`bun:\"title\"` +// maker:type_db=[^,\n]+\n", readFile(t, file))
}

// FK-колонка: тип и колонка выводятся из первичного ключа таблицы-цели; запрос несёт только цель (FAQ 1, 5, 9).
func TestForeignKeyDerivedFromTargetPrimaryKey(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "product"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	userIdAttr := attributeNamed(a, "user", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+userIdAttr, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "review"})

	file := filepath.Join(dir, "shop/entity/review.go")
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "product_id", "type": "fk", "fk_table": "product"})
	assert.Contains(t, readFile(t, file), "maker:type_db=integer,fk=product|id")
	attr := attributeNamed(a, "review", "product_id")
	assert.Equal(t, "fk", attr["type"])
	assert.Equal(t, "product", attr["fk_table"])
	assert.Equal(t, "id", attr["fk_column"])
	assert.Equal(t, "int", attr["fk_type"])

	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})
	assert.Contains(t, readFile(t, file), "maker:type_db=uuid,fk=user|uuid")
	assert.Equal(t, "uuid", attributeNamed(a, "review", "user_id")["fk_type"])

	assert.NotEmpty(t, errorsOf(a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "x", "type": "fk", "fk_table": "missing"})), "цель — не таблица сервиса")
	assert.NotEmpty(t, errorsOf(a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "y", "type": "int", "fk_table": "product"})), "fk_table только у типа fk")
}

// Строка PK (FAQ 2, 8): удалить нельзя (409), тип только int/uuid, NULL и Default не задаются,
// флаг PK у обычной колонки не ставится и не снимается — ошибки полей, значения в черновике.
func TestPrimaryKeyRow(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	file := filepath.Join(dir, "shop/entity/product.go")
	before := readFile(t, file)

	idAttr := attributeNamed(a, "product", "id")["id"].(string)
	code, _ := a.do("DELETE", "/api/attribute/"+idAttr, nil)
	assert.Equal(t, http.StatusConflict, code, "PK нельзя удалить")
	assert.Equal(t, before, readFile(t, file))

	assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/attribute/"+idAttr, map[string]any{"name_db": "id", "type": "string", "primary_key": true})), "тип PK — int или uuid")
	assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/attribute/"+idAttr, map[string]any{"name_db": "id", "type": "int", "primary_key": true, "nullable": true})), "у PK нет NULL")
	assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/attribute/"+idAttr, map[string]any{"name_db": "id", "type": "int", "primary_key": true, "default": "5"})), "у PK нет Default")
	assert.Equal(t, before, readFile(t, file))

	titleId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": titleId, "name_db": "title", "type": "string"})
	assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/attribute/"+titleId, map[string]any{"name_db": "title", "type": "string", "primary_key": true})), "флаг PK у обычной колонки не ставится")
	assert.NotEmpty(t, errorsOf(a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "code", "type": "int", "primary_key": true})), "новая колонка не PK")
	title := attributeNamed(a, "product", "title")
	assert.Equal(t, true, title["draft"], "флаг — только в черновике")
	assert.Contains(t, errorNames(title), "primary_key")
	assert.NotContains(t, readFile(t, file), `bun:"title,pk"`)
}

// entityIdNamed — id таблицы по имени из GET /api/tree.
func entityIdNamed(a *api, name string) string {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] == name {
				return e["id"].(string)
			}
		}
	}
	a.t.Fatalf("table %s not found in tree", name)
	return ""
}

// currentMigrationUp — up текущей миграции первого сервиса.
func currentMigrationUp(a *api) string {
	a.t.Helper()
	m, ok := services(a)[0]["migration"].(map[string]any)
	require.True(a.t, ok, "migration в дереве")
	return m["up"].(string)
}

// Ссылающиеся FK следуют за целью (FAQ 6): смена типа PK цели и переименования
// таблицы и PK переписывают файл ссылающейся колонки и попадают в миграцию.
func TestForeignKeyFollowsTarget(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	postId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": postId, "name": "post"})
	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})
	categoryId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": categoryId, "name": "category"})
	a.ok("POST", "/api/attribute/entity/"+categoryId, map[string]any{"id": uuid.New().String(), "name_db": "parent_id", "type": "fk", "fk_table": "category", "nullable": true})

	post := filepath.Join(dir, "shop/entity/post.go")
	assert.Contains(t, readFile(t, post), "maker:type_db=integer,fk=user|id")
	// перечитывание фиксирует схему: следующая миграция — разница с ней
	a.ok("POST", "/api/service/reload", nil)

	userPk := attributeNamed(a, "user", "id")["id"].(string)
	pkKeep(a, userPk, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	// PK получил имя по типу (uuid); Keep — имя FK-колонки прежнее (TASK п. 3)
	assert.Contains(t, readFile(t, post), "maker:type_db=uuid,fk=user|uuid")
	assert.Contains(t, readFile(t, post), "uuid.UUID")
	assert.Equal(t, "uuid", attributeNamed(a, "post", "user_id")["fk_type"])
	up := currentMigrationUp(a)
	assert.Contains(t, up, "ALTER TABLE post DROP CONSTRAINT post_user_id_fkey")
	assert.Contains(t, up, `ALTER TABLE post ADD CONSTRAINT post_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user" (uuid)`)

	a.ok("PUT", "/api/entity/"+entityIdNamed(a, "user"), map[string]any{"name": "account"})
	pkKeep(a, userPk, map[string]any{"name_db": "uid", "type": "uuid", "primary_key": true, "default": "gen_random_uuid()"})
	assert.Contains(t, readFile(t, post), "maker:type_db=uuid,fk=account|uid")
	attr := attributeNamed(a, "post", "user_id")
	assert.Equal(t, "account", attr["fk_table"])
	assert.Equal(t, "uid", attr["fk_column"])
	assert.Contains(t, currentMigrationUp(a), "ALTER TABLE post ADD CONSTRAINT post_user_id_fkey FOREIGN KEY (user_id) REFERENCES account (uid)")

	// самоссылка — та же логика
	categoryPk := attributeNamed(a, "category", "id")["id"].(string)
	pkKeep(a, categoryPk, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/category.go")), "maker:type_db=uuid,fk=category|uuid")
	assert.Contains(t, currentMigrationUp(a), "ALTER TABLE category ADD CONSTRAINT category_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES category (uuid)")

	// новая цель в самой правке — по имени, а не по снимку
	userId := attributeNamed(a, "post", "user_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+userId, map[string]any{"name_db": "user_id", "type": "fk", "fk_table": "category"})
	assert.Contains(t, readFile(t, post), "maker:type_db=uuid,fk=category|uuid")
}

// Unique (FAQ 34): флаг пишется в комментарий maker (,unique) и в миграцию ограничением product_title_key.
func TestUniqueColumn(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	titleId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": titleId, "name_db": "title", "type": "string", "unique": true})

	file := filepath.Join(dir, "shop/entity/product.go")
	assert.Contains(t, readFile(t, file), "`bun:\"title\"`")
	assert.Regexp(t, "// maker:type_db=[^,\n]+,unique\n", readFile(t, file))
	assert.Equal(t, true, attributeNamed(a, "product", "title")["unique"])
	assert.Contains(t, migrationUp(a, serviceId), "product_title_key UNIQUE")

	a.ok("PUT", "/api/attribute/"+titleId, map[string]any{"name_db": "title", "type": "string", "unique": false})
	assert.NotContains(t, readFile(t, file), ",unique")
	assert.Equal(t, false, attributeNamed(a, "product", "title")["unique"])

	// у первичного ключа флага нет: ключ и так уникален, Unique в UI только показывается
	pkId := attributeNamed(a, "product", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": true, "unique": true})
	assert.Equal(t, false, attributeNamed(a, "product", "id")["unique"])
	assert.Contains(t, readFile(t, file), "// maker:type_db=serial\n")
}

// migrationUp — текст up текущей миграции сервиса из дерева.
func migrationUp(a *api, serviceId string) string {
	a.t.Helper()
	for _, s := range services(a) {
		if s["id"] == serviceId {
			if m, ok := s["migration"].(map[string]any); ok {
				up, _ := m["up"].(string)
				return up
			}
		}
	}
	return ""
}

// entityNamed — таблица по имени из GET /api/tree.
func entityNamed(a *api, name string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] == name {
				return e
			}
		}
	}
	a.t.Fatalf("table %s not found in tree", name)
	return nil
}

// linkIds — id связующих колонок таблицы в порядке дерева.
func linkIds(a *api, entity string) []string {
	a.t.Helper()
	var out []string
	for _, attr := range list(entityNamed(a, entity)["attributes"]) {
		if attr["link"] == true {
			out = append(out, attr["id"].(string))
		}
	}
	return out
}

// Связка m2m (FAQ 28, 57): создаётся сразу с двумя таблицами — PK id, маркер и связующие
// post_id, tag_id в файле, имя post_tag; связующие — пара созданных колонок (без метки в файле): их не
// удалить и не сменить им тип, обычную FK после них — можно; после перечитывания роли те же (по m2m-связи).
func TestM2mTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"post", "tag", "user"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	for _, tables := range [][]string{{"post"}, {"post", "tag", "user"}, {"post", "nope"}} {
		assert.NotEmpty(t, strictErrors(a, "POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "bad", "link_tables": tables}), tables)
	}
	linkId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "post_tag", "link_tables": []string{"post", "tag"}})

	e := entityNamed(a, "post_tag")
	assert.Equal(t, true, e["m2m"])
	assert.Equal(t, false, entityNamed(a, "post")["m2m"])
	file := filepath.Join(dir, "shop/entity/post-tag.go")
	src := readFile(t, file)
	assert.NotContains(t, src, "maker:m2m")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/repository/di.go")), "\tdb.RegisterModel((*entity.PostTag)(nil))\n")
	assert.Contains(t, src, "maker:type_db=serial")
	assert.Contains(t, src, "maker:type_db=integer,fk=post|id\n")
	assert.Contains(t, src, "maker:type_db=integer,fk=tag|id\n")
	assert.NotContains(t, src, "link")

	attrs := list(e["attributes"])
	require.Len(t, attrs, 3)
	assert.Equal(t, "id", attrs[0]["name_db"])
	assert.Equal(t, false, attrs[0]["link"])
	for i, name := range []string{"post_id", "tag_id"} {
		assert.Equal(t, name, attrs[i+1]["name_db"])
		assert.Equal(t, true, attrs[i+1]["link"])
		assert.Equal(t, false, attrs[i+1]["draft"])
		assert.Equal(t, "fk", attrs[i+1]["type"])
	}
	links := linkIds(a, "post_tag")
	require.Len(t, links, 2)

	code, _ := a.do("DELETE", "/api/attribute/"+links[0], nil)
	assert.Equal(t, http.StatusConflict, code, "связующую не удалить")
	assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/attribute/"+links[0], map[string]any{"name_db": "post_id", "type": "int"})), "тип связующей — только fk")

	// обычная FK после связующих — не связующая, и после перечитывания тоже
	ownerId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+linkId, map[string]any{"id": ownerId, "name_db": "owner_id", "type": "fk", "fk_table": "user"})
	assert.Equal(t, false, attributeNamed(a, "post_tag", "owner_id")["link"])
	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
	assert.Len(t, linkIds(a, "post_tag"), 2)
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])
	assert.Equal(t, false, attributeNamed(a, "post_tag", "owner_id")["link"])
	a.ok("DELETE", "/api/attribute/"+attributeNamed(a, "post_tag", "owner_id")["id"].(string), nil)

	// имя связки; самоссылка — второе имя колонки с номером; занятое имя таблицы — 409
	serviceId = services(a)[0]["id"].(string) // id после перечитывания новые
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "likes", "link_tables": []string{"post", "user"}})
	assert.Len(t, linkIds(a, "likes"), 2)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user_user", "link_tables": []string{"user", "user"}})
	assert.Equal(t, true, attributeNamed(a, "user_user", "user_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "user_user", "user_id_2")["link"])
	assert.NotEmpty(t, strictErrors(a, "POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post_tag", "link_tables": []string{"post", "tag"}}), "занятое имя таблицы")
}

// replaceInFile заменяет old на new в файле; old должен быть в файле.
func replaceInFile(t *testing.T, path, old, new string) {
	t.Helper()
	src := readFile(t, path)
	require.Contains(t, src, old)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(src, old, new, 1)), 0o644))
}

// Связующие колонки — пара из кода связей, а не первые две FK (FAQ 3, 7): связка с тремя FK, m2m-связь
// в коде выбирает 2-ю и 3-ю — они связующие после перечитывания, первую можно удалить; переименование
// связки пару сохраняет (связи переписываются по ней).
func TestM2mLinkPairFromRelations(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"post", "tag", "user"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	linkId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": linkId, "name": "post_tag", "link_tables": []string{"post", "tag"}})
	a.ok("POST", "/api/attribute/entity/"+linkId, map[string]any{"id": uuid.New().String(), "name_db": "owner_id", "type": "fk", "fk_table": "user"})

	// m2m-связь в коде — tag ↔ user через tag_id и owner_id
	replaceInFile(t, filepath.Join(dir, "shop/entity/post.go"), "\tTags []Tag `bun:\"m2m:post_tag,join:Post=Tag\"`\n", "")
	replaceInFile(t, filepath.Join(dir, "shop/entity/tag.go"), "\tPosts []Post `bun:\"m2m:post_tag,join:Tag=Post\"`", "\tUsers []User `bun:\"m2m:post_tag,join:Tag=Owner\"`")
	a.ok("POST", "/api/service/reload", nil)

	assert.Equal(t, false, attributeNamed(a, "post_tag", "post_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "tag_id")["link"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "owner_id")["link"])
	code, _ := a.do("DELETE", "/api/attribute/"+attributeNamed(a, "post_tag", "tag_id")["id"].(string), nil)
	assert.Equal(t, http.StatusConflict, code, "связующую не удалить")
	a.ok("DELETE", "/api/attribute/"+attributeNamed(a, "post_tag", "post_id")["id"].(string), nil)

	a.ok("PUT", "/api/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"name": "tag_user", "m2m": true})
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/tag.go")), "m2m:tag_user,join:Tag=Owner")
	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, []string{
		attributeNamed(a, "tag_user", "tag_id")["id"].(string),
		attributeNamed(a, "tag_user", "owner_id")["id"].(string),
	}, linkIds(a, "tag_user"))
}

// newPostTag — сервис shop с таблицами post, tag и связкой post_tag.
func newPostTag(t *testing.T, dir string) *api {
	a := newAPI(t, dir)
	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"post", "tag", "x"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post_tag", "link_tables": []string{"post", "tag"}})
	return a
}

// Выключаемый PK связки (FAQ 29, 40): без PK ключ составной из связующих, строка PK — черновик
// (после перечитывания — id/int, выключенная); включение возвращает колонку первой.
func TestM2mPrimaryKeyToggle(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	file := filepath.Join(dir, "shop/entity/post-tag.go")
	assert.Equal(t, true, attributeNamed(a, "post", "id")["pk_row"])

	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": false})
	src := readFile(t, file)
	assert.NotContains(t, src, "\tId ")
	assert.Contains(t, src, `bun:"post_id,pk"`)
	assert.Contains(t, src, `bun:"tag_id,pk"`)
	assert.Contains(t, src, "maker:type_db=integer,fk=post|id\n")
	assert.Contains(t, currentMigrationUp(a), "CONSTRAINT post_tag_pkey PRIMARY KEY (post_id,tag_id)")

	attrs := list(entityNamed(a, "post_tag")["attributes"])
	assert.Equal(t, pkId, attrs[0]["id"])
	assert.Equal(t, true, attrs[0]["pk_row"])
	assert.Equal(t, false, attrs[0]["primary_key"])
	assert.Equal(t, true, attrs[0]["draft"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "post_id")["primary_key"])
	assert.Equal(t, false, attributeNamed(a, "post_tag", "post_id")["pk_row"])

	assert.NotEmpty(t, errorsOf(a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "nullable": true})), "у выключенной строки PK нет NULL")
	code, _ := a.do("DELETE", "/api/attribute/"+pkId, nil)
	assert.Equal(t, http.StatusConflict, code, "строку PK не удалить")
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "key", "type": "uuid"})
	assert.Equal(t, "uuid", attributeNamed(a, "post_tag", "key")["type"])
	assert.Equal(t, src, readFile(t, file), "черновик строки PK файл не меняет")

	xId := entityIdNamed(a, "x")
	out := a.ok("POST", "/api/attribute/entity/"+xId, map[string]any{"id": uuid.New().String(), "name_db": "post_tag_id", "type": "fk", "fk_table": "post_tag"})
	assert.Equal(t, []string{"fk_table: table 'post_tag' has no single primary key"}, errorsOf(out), "цель без одиночного PK")

	// перечитывание: черновик строки PK сохраняется (FAQ 8) — key/uuid, выключенная, с тем же id
	a.ok("POST", "/api/service/reload", nil)
	attrs = list(entityNamed(a, "post_tag")["attributes"])
	assert.Equal(t, "key", attrs[0]["name_db"])
	assert.Equal(t, "uuid", attrs[0]["type"])
	assert.Equal(t, true, attrs[0]["pk_row"])
	assert.Equal(t, false, attrs[0]["primary_key"])
	assert.Equal(t, pkId, attrs[0]["id"])
	assert.Equal(t, pkId, list(entityNamed(a, "post_tag")["attributes"])[0]["id"])

	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	src = readFile(t, file)
	assert.Regexp(t, "struct \\{\n\tbun.BaseModel `bun:\"table:post_tag\"`\n\n\tId +uuid.UUID `bun:\"id,pk\"`", src)
	assert.Contains(t, src, `bun:"post_id"`)
	assert.Contains(t, src, `bun:"tag_id"`)
	attrs = list(entityNamed(a, "post_tag")["attributes"])
	assert.Equal(t, true, attrs[0]["primary_key"])
	assert.Equal(t, false, attrs[0]["draft"])

	// выключение PK связки, на которую ссылаются, — список связанных колонок, файл не меняется (TASK п. 5)
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "x"), map[string]any{"id": uuid.New().String(), "name_db": "post_tag_id", "type": "fk", "fk_table": "post_tag"})
	src = readFile(t, file) // обратная связь Xes в связке
	out = a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "uuid", "primary_key": false})
	// записанная x.post_tag_id и черновик x.post_tag_id, созданный при выключенном PK (№18)
	assert.Len(t, list(out["linked"].(map[string]any)["links"]), 2)
	assert.Equal(t, src, readFile(t, file))
}

// unlinkOnDisk — колонка column связки post_tag на диске после разрыва связи (FAQ 5): без fk=,
// без belongs-to и без m2m-связей связки в таблицах post и tag.
func unlinkOnDisk(t *testing.T, dir, column string) {
	t.Helper()
	entityDir := filepath.Join(dir, "shop/entity")
	drop := regexp.MustCompile(`(?m)^.*(m2m:post_tag,|rel:belongs-to,join:` + column + `=).*\n`)
	for _, name := range []string{"post-tag.go", "post.go", "tag.go"} {
		file := filepath.Join(entityDir, name)
		src := drop.ReplaceAllString(readFile(t, file), "")
		src = regexp.MustCompile(`(`+column+`.*maker:type_db=integer),fk=\w+\|id`).ReplaceAllString(src, "$1")
		require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
	}
}

// Колонка с ,pk связки без цели — часть составного ключа и после перечитывания (№6); выбор
// таблицы возвращает связующую колонку и m2m-связи.
func TestM2mPkColumnWithoutTarget(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	pkId := attributeNamed(a, "post_tag", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pkId, map[string]any{"name_db": "id", "type": "int", "primary_key": false})
	unlinkOnDisk(t, dir, "post_id")
	a.ok("POST", "/api/service/reload", nil)

	col := attributeNamed(a, "post_tag", "post_id")
	assert.Equal(t, "int", col["type"])
	assert.Equal(t, true, col["primary_key"])
	assert.Equal(t, false, col["pk_row"])
	assert.Equal(t, false, col["link"])
	assert.Equal(t, []any{}, col["errors"])
	assert.Equal(t, true, attributeNamed(a, "post_tag", "id")["pk_row"], "строка PK выключена")
	code, _ := a.do("DELETE", "/api/attribute/"+col["id"].(string), nil)
	assert.Equal(t, http.StatusConflict, code, "колонку составного ключа не удалить")

	out := a.ok("PUT", "/api/attribute/"+col["id"].(string), map[string]any{"name_db": "post_id", "type": "fk", "fk_table": "post", "primary_key": true})
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Equal(t, true, attributeNamed(a, "post_tag", "post_id")["link"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post.go")), "m2m:post_tag,")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/entity/post-tag.go")), `bun:"post_id,pk"`)
}

// Разорванная пара связки с включённым PK после перечитывания не угадывается по двум
// оставшимся FK (Р7): правка другой таблицы не пишет m2m tag↔author.
func TestM2mBrokenPairNotGuessed(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	serviceId := services(a)[0]["id"].(string)
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "author"})
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "author_id", "type": "fk", "fk_table": "author"})
	unlinkOnDisk(t, dir, "post_id")
	a.ok("POST", "/api/service/reload", nil)

	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "x"), map[string]any{"id": uuid.New().String(), "name_db": "note", "type": "text"})
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/tag.go")), "m2m:")
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/author.go")), "m2m:")
	assert.Equal(t, false, attributeNamed(a, "post_tag", "tag_id")["link"])
}

// Связи bun в файлах моделей (FAQ 31–39): выводятся из FK, автоимена пересчитываются при
// переименованиях, ручное имя сохраняется, связь без имени не пишется; имя колонки, занятое
// ручным именем связи, — 409.
func TestRelationsWrittenToModels(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	postId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": postId, "name": "post"})
	fkId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": fkId, "name_db": "user_id", "type": "fk", "fk_table": "user"})

	post := filepath.Join(dir, "shop/entity/post.go")
	user := filepath.Join(dir, "shop/entity/user.go")
	assert.Contains(t, readFile(t, post), "\n\n\tUser *User `bun:\"rel:belongs-to,join:user_id=id\"`\n}")
	assert.Contains(t, readFile(t, user), "\n\n\tPosts []Post `bun:\"rel:has-many,join:id=user_id\"`\n}")

	a.ok("PUT", "/api/entity/"+postId, map[string]any{"name": "article"})
	post = filepath.Join(dir, "shop/entity/article.go")
	assert.Contains(t, readFile(t, user), "\tArticles []Article `bun:\"rel:has-many,join:id=user_id\"`")
	assert.NotContains(t, readFile(t, user), "Posts")

	// ручное имя (правка файла) переживает переименование FK
	src := strings.Replace(readFile(t, post), "\tUser *User", "\tWriter *User", 1)
	require.NoError(t, os.WriteFile(post, []byte(src), 0o644))
	a.ok("POST", "/api/service/reload", nil)
	fkId = attributeNamed(a, "article", "user_id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+fkId, map[string]any{"name_db": "author_id", "type": "fk", "fk_table": "user"})
	assert.Contains(t, readFile(t, post), "\tWriter *User `bun:\"rel:belongs-to,join:author_id=id\"`")

	// вторая FK на user: обратные стороны — с номером FK по порядку (Articles1, Articles2), серые с предупреждением
	articleId := entityIdNamed(a, "article")
	a.ok("POST", "/api/attribute/entity/"+articleId, map[string]any{"id": uuid.New().String(), "name_db": "editor_id", "type": "fk", "fk_table": "user"})
	assert.NotContains(t, readFile(t, user), "\tArticles ")
	assert.Regexp(t, "\tArticles1 +\\[\\]Article +`bun:\"rel:has-many,join:id=author_id\"`", readFile(t, user))
	assert.Regexp(t, "\tArticles2 +\\[\\]Article +`bun:\"rel:has-many,join:id=editor_id\"`", readFile(t, user))
	numbered := relationOf(a, "user", "has-many")
	assert.Equal(t, "", numbered["name"], "серое автоимя — подсказкой, поле пустое")
	assert.Equal(t, "Articles1", numbered["placeholder"])
	assert.Equal(t, "id", numbered["join_from"])
	assert.Equal(t, "author_id", numbered["join_to"])
	assert.Equal(t, "numbered", numbered["warn"])
	assert.Equal(t, []any{}, numbered["errors"])
	assert.Contains(t, readFile(t, post), "\tEditor *User `bun:\"rel:belongs-to,join:editor_id=id\"`")

	assert.NotEmpty(t, errorsOf(a.ok("POST", "/api/attribute/entity/"+articleId, map[string]any{"id": uuid.New().String(), "name_db": "writer", "type": "string"})), "Go-имя колонки занято ручным именем связи")

	// синхронизация идемпотентна: правка без изменения схемы связей файлы не меняет
	before := readFile(t, post)
	a.ok("PUT", "/api/attribute/"+attributeNamed(a, "article", "author_id")["id"].(string), map[string]any{"name_db": "author_id", "type": "fk", "fk_table": "user"})
	assert.Equal(t, before, readFile(t, post))
}

// relationOf — связь таблицы нужного вида из GET /api/tree (перечитывание меняет id узлов).
func relationOf(a *api, entity, kind string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] != entity {
				continue
			}
			for _, rel := range list(e["relations"]) {
				if rel["kind"] == kind {
					return rel
				}
			}
		}
	}
	a.t.Fatalf("relation %s of %s not found in tree", kind, entity)
	return nil
}

func TestRelationRename(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "category"})
	categoryId := entityIdNamed(a, "category")
	a.ok("POST", "/api/attribute/entity/"+categoryId, map[string]any{"id": uuid.New().String(), "name_db": "parent_id", "type": "fk", "fk_table": "category"})

	file := filepath.Join(dir, "shop/entity/category.go")
	children := relationOf(a, "category", "has-many")
	// обратная связь самоссылки — автоимя по таблице: в файле есть, в UI серым с предупреждением
	assert.Equal(t, []any{}, children["errors"])
	assert.Equal(t, "", children["name"])
	assert.Equal(t, "Categories", children["placeholder"])
	assert.Equal(t, "self", children["warn"])
	assert.Contains(t, readFile(t, file), "\tCategories []Category `bun:\"rel:has-many,join:id=parent_id\"`")
	childrenId := children["id"].(string)

	a.ok("PUT", "/api/relation/"+childrenId, map[string]any{"name": "Children"})
	assert.Contains(t, readFile(t, file), "\tChildren []Category `bun:\"rel:has-many,join:id=parent_id\"`")

	a.ok("POST", "/api/service/reload", nil)
	children = relationOf(a, "category", "has-many")
	assert.Equal(t, childrenId, children["id"], "id связи от имён не меняется")
	assert.Equal(t, "Children", children["name"])
	assert.Equal(t, []any{}, children["errors"])

	parentId := relationOf(a, "category", "belongs-to")["id"].(string)
	src := regexp.MustCompile(`\tParent(\s+)\*Category`).ReplaceAllString(readFile(t, file), "\tUp$1*Category")
	require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, "Up", relationOf(a, "category", "belongs-to")["name"])

	a.ok("PUT", "/api/relation/"+parentId, map[string]any{"name": ""})
	assert.Regexp(t, "\tParent\\s+\\*Category\\s+`bun:\"rel:belongs-to,join:parent_id=id\"`", readFile(t, file))

	code, _ := a.do("PUT", "/api/relation/"+parentId, map[string]any{"name": "Children"})
	assert.Equal(t, http.StatusConflict, code, "имя занято другой связью таблицы")
	code, _ = a.do("PUT", "/api/relation/"+childrenId, map[string]any{"name": "ParentId"})
	assert.Equal(t, http.StatusConflict, code, "имя занято Go-именем колонки")
	code, _ = a.do("PUT", "/api/relation/"+uuid.New().String(), map[string]any{"name": "Other"})
	assert.Equal(t, http.StatusNotFound, code, "неизвестный id связи")
}

// TestSameTargetRelationsHaveOwnIds — две обратные связи к одной цели из разных таблиц: разные id,
// PUT переименовывает нужную (CODE_REVIEW №2).
func TestSameTargetRelationsHaveOwnIds(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"user", "post", "comment"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post"), map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "comment"), map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "fk", "fk_table": "user"})

	posts := relationTo(a, "user", "has-many", "post")
	comments := relationTo(a, "user", "has-many", "comment")
	assert.NotEqual(t, posts["id"], comments["id"], "обратные связи к одной цели из разных таблиц — разные id")

	a.ok("PUT", "/api/relation/"+posts["id"].(string), map[string]any{"name": "Articles"})
	file := filepath.Join(dir, "shop/entity/user.go")
	assert.Contains(t, readFile(t, file), "Articles []Post")
	assert.Contains(t, readFile(t, file), "Comments []Comment", "вторая связь не тронута")
	assert.Equal(t, "Comments", relationTo(a, "user", "has-many", "comment")["name"])
}

// relationTo — связь таблицы entity нужного вида к таблице table из GET /api/tree.
func relationTo(a *api, entity, kind, table string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] != entity {
				continue
			}
			for _, rel := range list(e["relations"]) {
				if rel["kind"] == kind && rel["table"] == table {
					return rel
				}
			}
		}
	}
	a.t.Fatalf("relation %s of %s to %s not found in tree", kind, entity, table)
	return nil
}

// Тег связи в шаблоне — вид и стороны join (`▶Tag◀,join:▶JoinFrom◀=▶JoinTo◀`): ручное имя связи m2m
// читается из файла и переживает перечитывание, файл без изменений схемы не меняется.
func TestM2mRelationNameSurvivesReload(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, name := range []string{"post", "tag"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": name})
	}
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "post_tag", "link_tables": []string{"post", "tag"}})

	file := filepath.Join(dir, "shop/entity/tag.go")
	assert.Contains(t, readFile(t, file), "\tPosts []Post `bun:\"m2m:post_tag,join:Tag=Post\"`")
	src := strings.Replace(readFile(t, file), "\tPosts []Post", "\tArticles []Post", 1)
	require.NoError(t, os.WriteFile(file, []byte(src), 0o644))

	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, "Articles", relationOf(a, "tag", "m2m")["name"])

	// правка, не меняющая связи, файл не трогает
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post"), map[string]any{"id": uuid.New().String(), "name_db": "title", "type": "string"})
	assert.Equal(t, src, readFile(t, file))
}

// Колонки времени с кнопок «+ created_at/updated_at/deleted_at»: datetime; created_at — Default now(),
// updated_at и deleted_at — NULL с Default NULL. Тело — как у фронтенда (timestampColumnBody).
func TestTimestampColumns(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	postId := entityIdNamed(a, "post")
	for _, c := range []struct {
		name     string
		nullable bool
		def      string
	}{{"created_at", false, "now()"}, {"updated_at", true, "NULL"}, {"deleted_at", true, "NULL"}} {
		a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{
			"id": uuid.New().String(), "name_db": c.name, "type": "datetime", "length": 0, "default": c.def,
			"fk_table": "", "nullable": c.nullable, "primary_key": false, "unique": false,
		})
		attr := attributeNamed(a, "post", c.name)
		assert.Equal(t, "datetime", attr["type"], c.name)
		assert.Equal(t, c.nullable, attr["nullable"], c.name)
		assert.Equal(t, c.def, attr["default"], c.name)
		assert.Equal(t, false, attr["draft"], c.name)
	}
	src := readFile(t, filepath.Join(dir, "shop/entity/post.go"))
	assert.Regexp(t, "\tCreatedAt +time.Time +`bun:\"created_at\"` // maker:type_db=timestamp[^,\n]*,default=now\\(\\)", src)
	assert.Regexp(t, "\tUpdatedAt +\\*time.Time +`bun:\"updated_at\"` // maker:type_db=timestamp[^,\n]*,default=NULL", src)
	assert.Regexp(t, "\tDeletedAt +\\*time.Time +`bun:\"deleted_at\"` // maker:type_db=timestamp[^,\n]*,default=NULL", src)
}

// Default по типу (кнопка «auto»): значения пишутся в модель и читаются обратно после перечитывания.
func TestTypeDefaults(t *testing.T) {
	dir := t.TempDir()
	a := newPostTag(t, dir)
	postId := entityIdNamed(a, "post")
	defaults := map[string]string{
		"int": "0", "float": "0", "bool": "false", "string": "''", "text": "''", "uuid": "gen_random_uuid()",
		"json": "'{}'", "datetime": "now()", "date": "now()", "time": "now()",
	}
	for typ, def := range defaults {
		a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{
			"id": uuid.New().String(), "name_db": "c_" + typ, "type": typ, "length": 0, "default": def,
			"fk_table": "", "nullable": false, "primary_key": false, "unique": false,
		})
	}
	a.ok("POST", "/api/service/reload", nil)
	for typ, def := range defaults {
		attr := attributeNamed(a, "post", "c_"+typ)
		assert.Equal(t, typ, attr["type"], typ)
		assert.Equal(t, def, attr["default"], typ)
	}
}
