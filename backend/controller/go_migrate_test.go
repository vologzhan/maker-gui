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

// loaderTest — тест загрузчика миграций; дописывается в сгенерированный сервис,
// в шаблон не попадает (Postgres для него не нужен).
const loaderTest = `package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, text string) {
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "20261209160000.up.sql", "CREATE TABLE b ();\n")
	write(t, dir, "20261209153000.down.sql", "DROP TABLE a;\n")
	write(t, dir, "20261209153000.up.sql", "CREATE TABLE a ();\n")
	write(t, dir, "README.md", "not a migration")

	files, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("want 2 migrations, got %+v", files)
	}
	if files[0].Name != "20261209153000" || files[0].Up != "CREATE TABLE a ();\n" || files[0].Down != "DROP TABLE a;\n" {
		t.Errorf("first: %+v", files[0])
	}
	if files[1].Name != "20261209160000" || files[1].Up != "CREATE TABLE b ();\n" || files[1].Down != "" {
		t.Errorf("second: %+v", files[1])
	}

	write(t, dir, "20240109_init.up.sql", "SELECT 1;\n")
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "20240109_init.up.sql") {
		t.Errorf("want error with file name, got %v", err)
	}
}
`

// Сервис шаблона go: Makefile с migrate-up/migrate-down, загрузчик миграций
// читает <ts>.up.sql/.down.sql по возрастанию и не пропускает файлы с чужим именем (FAQ 23, 25).
func TestGoServiceMigrations(t *testing.T) {
	if testing.Short() {
		t.Skip("запускает go test в сгенерированном сервисе")
	}
	dir := t.TempDir()
	a := newAPI(t, dir)
	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "shop", "template": "go"})
	service := filepath.Join(dir, "shop")

	makefile := readFile(t, filepath.Join(service, "Makefile"))
	assert.Contains(t, makefile, "migrate-up:\n\tgo run . migrate up\n")
	assert.Contains(t, makefile, "migrate-down:\n\tgo run . migrate down\n")

	require.NoError(t, os.WriteFile(filepath.Join(service, "util/migrate/load_test.go"), []byte(loaderTest), 0o644))
	cmd := exec.Command("go", "test", "./util/migrate/")
	cmd.Dir = service
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go test:\n%s", out)
}
