package controller_test

import (
	"os"
	"os/exec"
	"path/filepath"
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
			a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{
				"id": uuid.New().String(), "name_db": "c_" + typ, "type": typ, "nullable": typ == "json",
			})
		}
	}

	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "product"})
	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"id": dtoId, "name": "tag"})
	a.ok("POST", "/api/field/parent/"+dtoId, map[string]any{"id": uuid.New().String(), "part": "dto", "name": "title", "type": "string"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "get", "method": "GET", "path": "/:id"})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"id": uuid.New().String(), "part": "request", "name": "limit", "type": "int", "source": "query"})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"id": uuid.New().String(), "part": "response", "name": "tags", "type": "tag", "array": true})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"id": uuid.New().String(), "part": "response", "name": "created_at", "type": "datetime", "optional": true})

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
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "get", "method": "GET"})
	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"id": dtoId, "name": "tag"})
	a.ok("POST", "/api/field/parent/"+dtoId, map[string]any{"id": uuid.New().String(), "part": "dto", "name": "title", "type": "string"})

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
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "get", "method": "GET", "path": "/:id"})
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "archive", "method": "POST", "path": "/archive"})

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
