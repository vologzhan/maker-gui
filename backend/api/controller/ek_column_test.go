package controller_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// ekFixture — сервис shop с таблицей user (PK id int) и сервис crm с таблицей order, куда
// добавляется колонка ek на user сервиса shop.
func ekFixture(t *testing.T, dir string) (*api, string, string) {
	t.Helper()
	a := newAPI(t, dir)
	shopId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": shopId, "name": "shop", "template": "go"})
	a.ok("POST", "/api/entity/service/"+shopId, map[string]any{"id": uuid.New().String(), "name": "user"})

	crmId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": crmId, "name": "crm", "template": "go"})
	orderId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+crmId, map[string]any{"id": orderId, "name": "order"})

	return a, orderId, shopId
}

// Колонка ek: в комментарии entity — ссылка ek=сервис|таблица|PK, в БД — int без REFERENCES;
// после перечитывания — тип ek и тип int из PK цели (FAQ 4, 5).
func TestEkColumnWritesReference(t *testing.T) {
	dir := t.TempDir()
	a, orderId, _ := ekFixture(t, dir)

	colId := uuid.New().String()
	out := a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": colId, "name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user"})
	assert.Equal(t, []string{}, errorsOf(out))

	src := readFile(t, filepath.Join(dir, "crm/entity/order.go"))
	assert.Contains(t, src, "ek=shop|user|id")
	assert.NotContains(t, src, "fk=")

	up := crmMigrationUp(t, dir)
	assert.Contains(t, up, "user_id integer")
	assert.NotContains(t, up, "REFERENCES")

	a.ok("POST", "/api/service/reload", nil)
	col := attributeNamed(a, "order", "user_id")
	assert.Equal(t, "ek", col["type"])
	assert.Equal(t, "shop", col["ek_service"])
	assert.Equal(t, "user", col["ek_table"])
	assert.Equal(t, "id", col["ek_column"])
	assert.Equal(t, "int", col["ek_type"])
}

// crmMigrationUp — миграция сервиса crm (файл up): ссылка EK в ней — обычная колонка без REFERENCES (FAQ 4).
func crmMigrationUp(t *testing.T, dir string) string {
	t.Helper()
	for _, f := range migrationFiles(t, dir, "crm") {
		if strings.HasSuffix(f, ".up.sql") {
			return readFile(t, filepath.Join(dir, "crm/migrations", f))
		}
	}
	t.Fatal("миграция crm не найдена")

	return ""
}

// Цель с PK uuid: тип ek_type — uuid, в комментарии — PK цели.
func TestEkColumnUuidTarget(t *testing.T) {
	dir := t.TempDir()
	a, orderId, _ := ekFixture(t, dir)
	userPk := attributeNamed(a, "user", "id")
	a.ok("PUT", "/api/attribute/"+userPk["id"].(string), map[string]any{"name_db": "uuid", "type": "uuid", "primary_key": true, "default": "gen_random_uuid()"})

	colId := uuid.New().String()
	out := a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": colId, "name_db": "user_uuid", "type": "ek", "ek_service": "shop", "ek_table": "user"})
	assert.Equal(t, []string{}, errorsOf(out))
	assert.Contains(t, readFile(t, filepath.Join(dir, "crm/entity/order.go")), "ek=shop|user|uuid")

	a.ok("POST", "/api/service/reload", nil)
	col := attributeNamed(a, "order", "user_uuid")
	assert.Equal(t, "uuid", col["ek_type"])
}

// Цель — ошибка поля: неизвестный сервис, неизвестная таблица, незаписанная таблица, свой сервис.
func TestEkColumnTargetErrors(t *testing.T) {
	dir := t.TempDir()
	a, orderId, shopId := ekFixture(t, dir)
	draftId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+shopId, map[string]any{"id": draftId, "name": "", "draft": true})

	cases := []struct {
		service, table string
		want           []string
	}{
		{"nope", "user", []string{"ek_service: service 'nope' not found"}},
		{"shop", "ghost", []string{"ek_table: table 'ghost' not found"}},
		{"shop", draftId, []string{"ek_table: table '" + draftId + "' is not saved"}},
		{"crm", "order", []string{"ek_service: service 'crm' is the same service"}},
	}
	for i, c := range cases {
		out := a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": uuid.New().String(), "name_db": "x_" + strconv.Itoa(i), "type": "ek", "ek_service": c.service, "ek_table": c.table})
		assert.Equal(t, c.want, errorsOf(out), "service %s, table %s", c.service, c.table)
	}
}

// Имя колонки ek — по имени таблицы и её PK в чужом сервисе (FAQ 4, правило FK).
func TestEkColumnName(t *testing.T) {
	dir := t.TempDir()
	a, orderId, _ := ekFixture(t, dir)

	out := a.ok("POST", "/api/attribute/name", map[string]any{"entity_id": orderId, "id": uuid.New().String(), "ek_service": "shop", "ek_table": "user"})
	assert.Equal(t, "user_id", out["name"])
}

// Сервис с колонкой ek собирается (FAQ 4).
func TestEkColumnServiceBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает сгенерированный сервис")
	}
	dir := t.TempDir()
	a, orderId, _ := ekFixture(t, dir)
	a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": uuid.New().String(), "name_db": "user_id", "type": "ek", "ek_service": "shop", "ek_table": "user"})

	goServiceBuild(t, filepath.Join(dir, "crm"))
}
