package controller_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Блок ...Plural, который шаблон go писал раньше, в существующем сервисе остаётся как есть,
// а колонка дописывается без ошибок (FAQ 27).
func TestExistingPluralBlockKept(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop"})
	entityId := uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "product"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": uuid.New().String(), "name_db": "id", "type_db": "serial", "primary_key": true})

	modelsFile := findFileWith(t, dir, "type Product struct")

	// файл, созданный старым текстом шаблона: блок Plural после структуры
	plural := "\ntype ProductPlural []*Product\n\n" +
		"func (m ProductPlural) ToDto() []dto.Product {\n" +
		"\tvar out []dto.Product\n" +
		"\tfor _, item := range m {\n" +
		"\t\tout = append(out, item.ToDto())\n" +
		"\t}\n" +
		"\treturn out\n" +
		"}\n"
	require.NoError(t, os.WriteFile(modelsFile, []byte(readFile(t, modelsFile)+plural), 0o644))

	// новый экземпляр движка читает существующий сервис
	b := newAPI(t, dir)
	sid := services(b)[0]["id"].(string)
	entity := entitiesOf(b, sid)[0]
	b.ok("POST", "/api/attribute/entity/"+entity["id"].(string), map[string]any{"id": uuid.New().String(), "name_db": "title", "type_db": "text"})

	got := readFile(t, modelsFile)
	assert.Contains(t, got, plural, "блок Plural не изменён")
	assert.Contains(t, got, "Title", "колонка дописана")
}

func findFileWith(t *testing.T, dir, text string) string {
	t.Helper()

	var found string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || found != "" {
			return err
		}
		if strings.Contains(readFile(t, path), text) {
			found = path
		}
		return nil
	})
	require.NoError(t, err)
	require.NotEmpty(t, found, "файл с %q не найден", text)

	return found
}
