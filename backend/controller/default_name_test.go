package controller_test

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// byName — узел списка с таким именем (ключ key).
func byName(t *testing.T, nodes []map[string]any, key, name string) map[string]any {
	t.Helper()
	for _, n := range nodes {
		if n[key] == name {
			return n
		}
	}
	t.Fatalf("node '%s' not found in %v", name, names(nodes, key))
	return nil
}

// Пустое имя таблицы — свободное имя по умолчанию; отметка переживает
// переименование сервиса и перечитывание, снимается непустым именем.
func TestEntityDefaultName(t *testing.T) {
	a := newAPI(t, t.TempDir())

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	firstId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": firstId, "name": ""})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": ""})

	entities := entitiesOf(a, serviceId)
	assert.Equal(t, []any{"new_table", "new_table_1"}, names(entities, "name"))
	assert.Equal(t, []any{true, true}, names(entities, "default_name"))

	a.ok("PUT", "/api/service/"+serviceId, map[string]any{"name": "market"})
	assert.Equal(t, []any{true, true}, names(entitiesOf(a, serviceId), "default_name"))

	a.ok("PUT", "/api/entity/"+firstId, map[string]any{"name": "users"})
	entities = entitiesOf(a, serviceId)
	assert.Equal(t, false, byName(t, entities, "name", "users")["default_name"])
	assert.Equal(t, true, byName(t, entities, "name", "new_table_1")["default_name"])

	a.ok("POST", "/api/service/reload", nil)
	sid := services(a)[0]["id"].(string)
	assert.NotEqual(t, serviceId, sid, "перечитывание меняет id")
	entities = entitiesOf(a, sid)
	assert.Equal(t, false, byName(t, entities, "name", "users")["default_name"])
	assert.Equal(t, true, byName(t, entities, "name", "new_table_1")["default_name"])
}

// Сервис по умолчанию — new-service, new-service-1 (kebab, FAQ 29).
func TestServiceDefaultName(t *testing.T) {
	a := newAPI(t, t.TempDir())

	firstId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": firstId, "name": "", "template": "go"})
	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "", "template": "go"})

	list := services(a)
	assert.Equal(t, []any{"new-service", "new-service-1"}, names(list, "name"))
	assert.Equal(t, []any{true, true}, names(list, "default_name"))

	// пустое имя у узла с именем по умолчанию — имя не меняется
	a.ok("PUT", "/api/service/"+firstId, map[string]any{"name": ""})
	assert.Equal(t, "new-service", serviceNode(a, firstId)["name"])

	a.ok("PUT", "/api/service/"+firstId, map[string]any{"name": "shop"})
	assert.Equal(t, false, serviceNode(a, firstId)["default_name"])

	// очищенное имя — снова имя по умолчанию
	a.ok("PUT", "/api/service/"+firstId, map[string]any{"name": ""})
	node := serviceNode(a, firstId)
	assert.Equal(t, "new-service", node["name"])
	assert.Equal(t, true, node["default_name"])
}

// Имена по умолчанию остальных узлов: колонка (и черновик), контроллер, endpoint
// (и черновик), DTO-тип, поле (и черновик) — с учётом занятых имён и черновиков.
func TestNodesDefaultName(t *testing.T) {
	a := newAPI(t, t.TempDir())

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "users"})

	attrPath := "/api/attribute/entity/" + entityId
	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "text"})
	a.ok("POST", attrPath, map[string]any{"id": uuid.New().String(), "name_db": ""})
	attrs := list(entitiesOf(a, serviceId)[0]["attributes"])
	assert.Equal(t, []any{"id", "new_column", "new_column_1"}, names(attrs, "name_db"))
	assert.Equal(t, []any{false, true, true}, names(attrs, "default_name"))

	ctlPath := "/api/controller/service/" + serviceId
	ctlId := uuid.New().String()
	a.ok("POST", ctlPath, map[string]any{"id": ctlId, "name": ""})
	a.ok("POST", ctlPath, map[string]any{"id": uuid.New().String(), "name": ""})
	ctls := controllersOf(a, serviceId)
	assert.Equal(t, []any{"new_controller", "new_controller_1"}, names(ctls, "name"))
	assert.Equal(t, []any{true, true}, names(ctls, "default_name"))

	epPath := "/api/endpoint/controller/" + ctlId
	epId := uuid.New().String()
	a.ok("POST", epPath, map[string]any{"id": epId, "name": "", "method": "GET"})
	a.ok("POST", epPath, map[string]any{"id": uuid.New().String(), "name": ""})
	eps := list(controllerNode(a, ctlId)["endpoints"])
	assert.Equal(t, []any{"new_endpoint", "new_endpoint_1"}, names(eps, "name"))
	assert.Equal(t, []any{true, true}, names(eps, "default_name"))

	dtoPath := "/api/dto/controller/" + ctlId
	dtoId := uuid.New().String()
	a.ok("POST", dtoPath, map[string]any{"id": dtoId, "name": ""})
	dtos := list(controllerNode(a, ctlId)["dtos"])
	assert.Equal(t, []any{"new_dto"}, names(dtos, "name"))
	assert.Equal(t, []any{true}, names(dtos, "default_name"))
	a.ok("POST", "/api/field/parent/"+dtoId, map[string]any{"id": uuid.New().String(), "part": "dto", "name": "", "type": "int"})

	fieldPath := "/api/field/parent/" + epId
	a.ok("POST", fieldPath, map[string]any{"id": uuid.New().String(), "part": "response", "name": "", "type": "string"})
	a.ok("POST", fieldPath, map[string]any{"id": uuid.New().String(), "part": "response", "name": ""})
	a.ok("POST", fieldPath, map[string]any{"id": uuid.New().String(), "part": "request", "name": ""})
	ep := list(controllerNode(a, ctlId)["endpoints"])[0]
	response := list(ep["response"])
	assert.Equal(t, []any{"new_field", "new_field_1"}, names(response, "name"))
	assert.Equal(t, []any{true, true}, names(response, "default_name"))
	assert.Equal(t, []any{"new_field"}, names(list(ep["request"]), "name"))

	// после перечитывания отметки записанных узлов сохраняются (черновики без родителя исчезают)
	a.ok("POST", "/api/service/reload", nil)
	sid := services(a)[0]["id"].(string)
	attrs = list(entitiesOf(a, sid)[0]["attributes"])
	assert.Equal(t, []any{"id", "new_column"}, names(attrs, "name_db"))
	assert.Equal(t, []any{false, true}, names(attrs, "default_name"))
	ctls = controllersOf(a, sid)
	assert.Equal(t, []any{true, true}, names(ctls, "default_name"))
	ctl := byName(t, ctls, "name", "new_controller")
	eps = list(ctl["endpoints"])
	assert.Equal(t, []any{"new_endpoint"}, names(eps, "name"))
	assert.Equal(t, []any{true}, names(eps, "default_name"))
	response = list(eps[0]["response"])
	assert.Equal(t, []any{"new_field"}, names(response, "name"))
	assert.Equal(t, []any{true}, names(response, "default_name"))
	dtos = list(ctl["dtos"])
	assert.Equal(t, []any{"new_dto"}, names(dtos, "name"))
	assert.Equal(t, []any{true}, names(dtos, "default_name"))
	fields := list(dtos[0]["fields"])
	assert.Equal(t, []any{"new_field"}, names(fields, "name"))
	assert.Equal(t, []any{true}, names(fields, "default_name"))
}

// Правка типа колонки с пустым именем (так шлёт фронт для узла с именем по
// умолчанию) оставляет имя и отметку.
func TestEditKeepsDefaultName(t *testing.T) {
	a := newAPI(t, t.TempDir())

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	colId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": colId, "name_db": "", "type": "string"})
	a.ok("PUT", "/api/attribute/"+colId, map[string]any{"name_db": "", "type": "int"})

	col := attributeNamed(a, "product", "new_column")
	assert.Equal(t, true, col["default_name"])
	assert.Equal(t, "int", col["type"])
}

// FK-колонка с пустым именем получает <таблица>_<PK таблицы>, если имя свободно (FAQ 43); занятое — прежнее
// правило имён по умолчанию; заданное вручную имя не меняется; смена FK-таблицы переименовывает.
func TestFkColumnDefaultName(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	for _, table := range []string{"user", "tag", "post", "account"} {
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": table})
	}
	postId := attributeOwnerId(a, "post")

	first := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": first, "name_db": "", "type": "fk", "fk_table": "user"})
	assert.Equal(t, "user_id", attributeNamed(a, "post", "user_id")["name_db"])

	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "fk", "fk_table": "user"})
	assert.Equal(t, "new_column", attributeNamed(a, "post", "new_column")["name_db"], "user_id занят — прежнее правило")

	a.ok("POST", "/api/attribute/entity/"+postId, map[string]any{"id": uuid.New().String(), "name_db": "owner", "type": "fk", "fk_table": "user"})
	assert.Equal(t, "owner", attributeNamed(a, "post", "owner")["name_db"])

	a.ok("PUT", "/api/attribute/"+first, map[string]any{"name_db": "", "type": "fk", "fk_table": "tag"})
	assert.Equal(t, "tag_id", attributeNamed(a, "post", "tag_id")["name_db"], "смена FK-таблицы переименовывает колонку по умолчанию")

	// имя — по PK таблицы-цели: у account ключ uid
	accountPk := attributeNamed(a, "account", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+accountPk, map[string]any{"name_db": "uid", "type": "int", "primary_key": true})
	a.ok("PUT", "/api/attribute/"+first, map[string]any{"name_db": "", "type": "fk", "fk_table": "account"})
	assert.Equal(t, "account_uid", attributeNamed(a, "post", "account_uid")["name_db"])
}

// attributeOwnerId — id таблицы по имени из дерева.
func attributeOwnerId(a *api, entity string) string {
	a.t.Helper()
	for _, s := range services(a) {
		for _, e := range list(s["entities"]) {
			if e["name"] == entity {
				return e["id"].(string)
			}
		}
	}
	a.t.Fatalf("entity %s not found", entity)
	return ""
}

// FK-колонка с именем <таблица>_<PK> следует за целью: переименование PK или таблицы-цели
// переименовывает её (новое имя занято — остаётся прежнее); ручное имя не меняется.
func TestFkColumnNameFollowsTarget(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	userId, profileId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": userId, "name": "user"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": profileId, "name": "profile"})
	userPk := attributeNamed(a, "user", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+userPk, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	a.ok("PUT", "/api/attribute/"+userPk, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true}) // вернуть имя id
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "fk", "fk_table": "user"})
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "owner", "type": "fk", "fk_table": "user"})
	a.ok("POST", "/api/service/reload", nil) // после перезапуска отметки имени по умолчанию нет — правило по имени

	pk := attributeNamed(a, "user", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pk, map[string]any{"name_db": "uuid", "type": "uuid", "primary_key": true})
	up := currentMigrationUp(a)
	assert.Contains(t, up, "ALTER TABLE profile RENAME COLUMN user_id TO user_uuid", "переименование, а не пересоздание")
	col := attributeNamed(a, "profile", "user_uuid")
	assert.Equal(t, "uuid", col["fk_column"])
	assert.Equal(t, "uuid", attributeNamed(a, "profile", "owner")["fk_column"], "ручное имя не меняется")
	src := readFile(t, filepath.Join(dir, "shop/entity/profile.go"))
	assert.Contains(t, src, "`bun:\"user_uuid\"` // maker:type_db=uuid,fk=user|uuid")
	assert.Contains(t, src, "rel:belongs-to,join:user_uuid=uuid")

	a.ok("PUT", "/api/entity/"+attributeOwnerId(a, "user"), map[string]any{"name": "account"})
	assert.Equal(t, "account", attributeNamed(a, "profile", "account_uuid")["fk_table"])

	// новое имя занято — колонка остаётся с прежним
	a.ok("POST", "/api/attribute/entity/"+attributeOwnerId(a, "profile"), map[string]any{"id": uuid.New().String(), "name_db": "account_key", "type": "string"})
	pk = attributeNamed(a, "account", "uuid")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pk, map[string]any{"name_db": "key", "type": "uuid", "primary_key": true})
	assert.Equal(t, "key", attributeNamed(a, "profile", "account_uuid")["fk_column"])
}

// Имя PK по типу: при смене типа PK с именем по прежнему типу (id у int, uuid у uuid) имя
// меняется на имя по новому типу; FK на таблицу следуют за ним. Заданное вручную имя и
// переименование в той же правке не меняются.
func TestPkNameFollowsType(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	profileId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "user"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": profileId, "name": "profile"})
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": uuid.New().String(), "name_db": "", "type": "fk", "fk_table": "user"})

	pk := attributeNamed(a, "user", "id")["id"].(string)
	a.ok("PUT", "/api/attribute/"+pk, map[string]any{"name_db": "id", "type": "uuid", "primary_key": true})
	assert.Equal(t, "uuid", attributeNamed(a, "user", "uuid")["type"])
	assert.Equal(t, "uuid", attributeNamed(a, "profile", "user_uuid")["fk_column"])

	a.ok("PUT", "/api/attribute/"+pk, map[string]any{"name_db": "uuid", "type": "int", "primary_key": true})
	assert.Equal(t, "int", attributeNamed(a, "user", "id")["type"])
	assert.Equal(t, "id", attributeNamed(a, "profile", "user_id")["fk_column"])

	// переименование в той же правке — имя из запроса
	a.ok("PUT", "/api/attribute/"+pk, map[string]any{"name_db": "key", "type": "uuid", "primary_key": true})
	assert.Equal(t, "uuid", attributeNamed(a, "user", "key")["type"])
	// заданное вручную имя при смене типа остаётся
	a.ok("PUT", "/api/attribute/"+pk, map[string]any{"name_db": "key", "type": "int", "primary_key": true})
	assert.Equal(t, "int", attributeNamed(a, "user", "key")["type"])
}
