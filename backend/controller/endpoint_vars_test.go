package controller_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Тела endpoint — переменные: дефолты пишутся при создании, удалённые руками не возвращаются.
func TestEndpointBodiesAreVariables(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "archive", "method": "POST", "path": "/archive"})

	epFile := filepath.Join(dir, "shop/controller/item/archive.go")
	diFile := filepath.Join(dir, "shop/controller/item/di.go")
	assert.Contains(t, readFile(t, epFile), "\t// todo di\n", "дефолт тела struct при создании")
	assert.Contains(t, readFile(t, epFile), "\tpanic(\"implement me\") // todo\n", "дефолт тела Handle при создании")
	assert.Contains(t, readFile(t, diFile), "/* todo di */", "дефолт инициализации при создании")

	// пользователь удалил дефолты руками и поправил тело Handle
	src := strings.Replace(readFile(t, epFile), "\t// todo di\n", "", 1)
	src = strings.Replace(src, "\tpanic(\"implement me\") // todo", "\treturn nil, nil // done", 1)
	require.NoError(t, os.WriteFile(epFile, []byte(src), 0o644))
	di := strings.Replace(readFile(t, diFile), "/* todo di */", "", 1)
	require.NoError(t, os.WriteFile(diFile, []byte(di), 0o644))

	// перечитывание: дерево запрашивает файлы заново
	services(a)
	assert.Contains(t, readFile(t, epFile), "\treturn nil, nil // done\n", "тело Handle сохранено")
	assert.NotContains(t, readFile(t, epFile), "todo di", "удалённый дефолт не возвращается")
	assert.NotContains(t, readFile(t, epFile), "implement me", "удалённый дефолт не возвращается")
	assert.NotContains(t, readFile(t, epFile), "maker:keep-di-endpoint")

	// переименование endpoint: тела и пустой struct сохраняются
	// правка на диске: первая попытка — ошибка без поля, файлы перечитаны, значения в черновике;
	// повтор проходит
	out := a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive_all", "method": "POST", "path": "/archive"})
	require.Len(t, list(out["errors"]), 1)
	assert.Equal(t, "", list(out["errors"])[0]["name"])
	epId = endpointNamed(a, "archive_all")
	a.ok("PUT", "/api/endpoint/"+epId, map[string]any{"name": "archive_all", "method": "POST", "path": "/archive"})
	renamed := readFile(t, filepath.Join(dir, "shop/controller/item/archive-all.go"))
	assert.Contains(t, renamed, "type ArchiveAll struct {\n}", "struct остаётся пустым")
	assert.Contains(t, renamed, "\treturn nil, nil // done\n", "тело Handle сохранено")
	assert.NotContains(t, renamed, "todo di")
	assert.NotContains(t, renamed, "implement me")
	assert.Contains(t, readFile(t, diFile), "&ArchiveAll{})", "инициализация без дефолта")
	assert.NotContains(t, readFile(t, diFile), "todo di")
}

// endpointNamed — id endpoint по имени после перечитывания (перечитывание меняет id).
func endpointNamed(a *api, name string) string {
	a.t.Helper()
	for _, s := range services(a) {
		for _, c := range list(s["controllers"]) {
			for _, ep := range list(c["endpoints"]) {
				if ep["name"] == name {
					return ep["id"].(string)
				}
			}
		}
	}
	a.t.Fatalf("endpoint %s not found in tree", name)
	return ""
}
