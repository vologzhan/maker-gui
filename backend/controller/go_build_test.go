package controller_test

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goServiceBuild собирает сгенерированный сервис шаблона go.
func goServiceBuild(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build:\n%s", out)
}

// Сервис шаблона go: две таблицы с колонками всех типов, контроллер, endpoint
// с полями request/response и DTO-тип, контроллер без endpoint — сервис собирается (FAQ 13, 33).
func TestGoServiceBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает сгенерированный сервис")
	}
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	for _, table := range []string{"product", "order_item"} {
		entityId := uuid.New().String()
		a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": table})
		for _, typ := range columnTypes(a) {
			if typ == "fk" {
				continue
			}
			a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{
				"id": uuid.New().String(), "name_db": "c_" + typ, "type": typ, "nullable": typ == "json",
			})
		}
		if table == "order_item" {
			a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{
				"id": uuid.New().String(), "name_db": "product_id", "type": "fk", "fk_table": "product",
			})
		}
	}

	// связка m2m: маркер и связующие колонки собираются
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "product_order_item", "link_tables": []string{"product", "order_item"}})
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/repository/di.go")), "\tdb.RegisterModel((*entity.ProductOrderItem)(nil))\n")

	// все виды связей bun: has-one (unique FK), самоссылка, m2m с именами и регистрацией связки
	tagId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": tagId, "name": "tag"})
	a.ok("POST", "/api/attribute/entity/"+tagId, map[string]any{"id": uuid.New().String(), "name_db": "parent_id", "type": "fk", "fk_table": "tag"})
	a.ok("POST", "/api/attribute/entity/"+tagId, map[string]any{"id": uuid.New().String(), "name_db": "product_id", "type": "fk", "fk_table": "product", "unique": true})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "order_item_tag", "link_tables": []string{"order_item", "tag"}})
	entityDir := filepath.Join(dir, "shop/entity")
	// gofmt выравнивает поля: сравнение с одним пробелом
	model := func(name string) string {
		return regexp.MustCompile(` +`).ReplaceAllString(readFile(t, filepath.Join(entityDir, name)), " ")
	}
	assert.Contains(t, model("product.go"), "\tTag *Tag `bun:\"rel:has-one,join:id=product_id\"`")
	assert.Contains(t, model("tag.go"), "\tParent *Tag `bun:\"rel:belongs-to,join:parent_id=id\"`")
	assert.Contains(t, model("tag.go"), "\tOrderItems []OrderItem `bun:\"m2m:order_item_tag,join:Tag=OrderItem\"`")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/repository/di.go")), "\tdb.RegisterModel((*entity.OrderItemTag)(nil))\n")
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/repository/di.go")), "(*entity.Tag)")

	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "product"})
	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"draft": true, "id": dtoId, "name": "tag"})
	a.ok("POST", "/api/field/parent/"+dtoId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "dto", "name": "title", "type": "string"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "get", "method": "GET", "path": "/:id"})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "request", "name": "limit", "type": "int", "source": "query"})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "response", "name": "tags", "type": "tag", "array": true})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "response", "name": "created_at", "type": "datetime", "optional": true})

	// контроллер без endpoint (FAQ 33)
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "empty"})

	goServiceBuild(t, filepath.Join(dir, "shop"))
}

func columnTypes(a *api) []string {
	var out []string
	for _, v := range a.ok("GET", "/api/tree", nil)["column_types"].([]any) {
		out = append(out, v.(string))
	}
	return out
}

// Репозиторий — файл на таблицу (FAQ 32): правка первой таблицы после создания
// второй не конфликтует с диском, оба репозитория на месте.
func TestGoRepositoryPerTable(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	firstId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": firstId, "name": "product"})
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": uuid.New().String(), "name": "order"})
	a.ok("PUT", "/api/entity/"+firstId, map[string]any{"name": "item"})

	for _, name := range []string{"item", "order"} {
		_, err := os.Stat(filepath.Join(dir, "shop", "repository", name+".go"))
		assert.NoError(t, err, name)
	}
}

// DTO-типы шаблона go и их поля читаются после перечитывания (FAQ 32).
func TestGoDtoAfterReload(t *testing.T) {
	a := newAPI(t, t.TempDir())

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": uuid.New().String(), "name": "get", "method": "GET"})
	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"draft": true, "id": dtoId, "name": "tag"})
	a.ok("POST", "/api/field/parent/"+dtoId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "dto", "name": "title", "type": "string"})

	a.ok("POST", "/api/service/reload", nil)
	dtos := list(controllersOf(a, services(a)[0]["id"].(string))[0]["dtos"])
	require.Len(t, dtos, 1)
	assert.Equal(t, "tag", dtos[0]["name"])
	assert.Equal(t, []any{"title"}, names(list(dtos[0]["fields"]), "name"))
}

// Маршруты контроллера регистрируются через http.Add в New, локальной func add нет (FAQ 3);
// после перечитывания шаблон читает свой вывод и маршруты на месте.
func TestGoEndpointsRegisteredByHttpAdd(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "go"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "product"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": uuid.New().String(), "name": "get", "method": "GET", "path": "/:id"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": uuid.New().String(), "name": "archive", "method": "POST", "path": "/archive"})

	diFile := filepath.Join(dir, "shop/controller/product/di.go")
	di := readFile(t, diFile)
	assert.Contains(t, di, "http.Add(", "маршруты через http.Add")
	assert.NotContains(t, di, "func add", "локальной func add нет")
	assert.Contains(t, di, `http.MethodGet, "/:id", (&Get{`, "endpoint GET на месте")
	assert.Contains(t, di, `http.MethodPost, "/archive", (&Archive{`, "endpoint POST на месте")

	a.ok("POST", "/api/service/reload", nil)
	di = readFile(t, diFile)
	assert.Contains(t, di, `http.MethodGet, "/:id"`, "после reload метод и путь прежние")
	assert.Contains(t, di, `http.MethodPost, "/archive"`, "после reload метод и путь прежние")
	goServiceBuild(t, filepath.Join(dir, "shop"))
}

// Связка регистрируется в di.go (FAQ 59): строка db.RegisterModel и импорт entity появляются с
// первой связкой и уходят с последней; признак m2m таблицы читается из di.go. di.go сервиса без
// связок (в том числе созданного до них) не меняется.
func TestGoDiRegistersLinkTables(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop", "template": "go"})
	for _, name := range []string{"post", "tag"} {
		a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": uuid.New().String(), "name": name})
	}
	di := filepath.Join(dir, "shop/repository/di.go")
	plain := readFile(t, di)
	require.NotContains(t, plain, "RegisterModel")
	require.NotContains(t, plain, "shop/entity")

	linkId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": linkId, "name": "post_tag", "link_tables": []string{"post", "tag"}})
	src := readFile(t, di)
	assert.Contains(t, src, "\t\"shop/entity\"\n")
	assert.Contains(t, src, "\t)\n\n\tdb.RegisterModel((*entity.PostTag)(nil))\n\n\treturn &Repositories{")
	assert.NotContains(t, readFile(t, filepath.Join(dir, "shop/entity/post-tag.go")), "maker:m2m")

	a.ok("POST", "/api/service/reload", nil)
	assert.Equal(t, true, entityNamed(a, "post_tag")["m2m"])
	assert.Equal(t, false, entityNamed(a, "post")["m2m"])
	assert.Len(t, linkIds(a, "post_tag"), 2)

	a.ok("DELETE", "/api/entity/"+entityIdNamed(a, "post_tag"), nil)
	assert.Equal(t, plain, readFile(t, di))
}

// Чекбокс m2m (FAQ 16): сервис собирается после включения связки, смены пары и снятия.
func TestGoServiceBuildsM2mCheckbox(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает сгенерированный сервис")
	}
	dir := t.TempDir()
	a := newPlainPostTag(t, dir)
	a.ok("POST", "/api/attribute/entity/"+entityIdNamed(a, "post_tag"), map[string]any{"id": uuid.New().String(), "name_db": "main_tag_id", "type": "fk", "fk_table": "tag"})
	svc := filepath.Join(dir, "shop")

	code, _ := putPostTag(a, true, "post_id", "tag_id")
	require.Equal(t, http.StatusOK, code)
	goServiceBuild(t, svc)
	code, _ = putPostTag(a, true, "post_id", "main_tag_id")
	require.Equal(t, http.StatusOK, code)
	goServiceBuild(t, svc)
	code, _ = putPostTag(a, false)
	require.Equal(t, http.StatusOK, code)
	goServiceBuild(t, svc)
}

// Переименование таблицы после перечитывания исходников меняет и имя Go-структуры: сервис собирается.
func TestGoRenameTableAfterReloadBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает сгенерированный сервис")
	}
	dir := t.TempDir()
	a, _ := userProfile(t, dir)

	code, out := renameWith(a, entityIdNamed(a, "user"), "account", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)

	src := readFile(t, filepath.Join(dir, "shop/entity/account.go"))
	assert.Contains(t, src, "type Account struct {")
	assert.NotContains(t, src, "User")
	goServiceBuild(t, filepath.Join(dir, "shop"))
}
