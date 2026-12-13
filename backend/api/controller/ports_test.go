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

// Порты нового сервиса: наименьшие свободные от дефолта из .env/.env.example всех сервисов в папке (FAQ 2).
func TestNewServicePortsFollowExisting(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "other"})
	for _, f := range []string{".env", ".env.example"} {
		path := filepath.Join(dir, "other", f)
		b := readFile(t, path)
		b = strings.Replace(b, "POSTGRES_PORT=5432", "POSTGRES_PORT=5433", 1)
		b = strings.Replace(b, "HTTP_PORT=8080", "HTTP_PORT=8081", 1)
		require.NoError(t, os.WriteFile(path, []byte(b), 0o644))
	}
	a.ok("POST", "/api/service/reload", nil)

	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "shop"})

	for _, f := range []string{".env", ".env.example"} {
		b := readFile(t, filepath.Join(dir, "shop", f))
		assert.Contains(t, b, "POSTGRES_PORT=5432\n", f)
		assert.Contains(t, b, "HTTP_PORT=8080\n", f)
	}
}

// Переименование не переписывает .env.example значением из .env (FAQ 5, 26).
func TestRenameKeepsDifferentPortsInEnvFiles(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)

	a.ok("POST", "/api/service", map[string]any{"id": uuid.New().String(), "name": "shop"})
	path := filepath.Join(dir, "shop", ".env")
	b := strings.Replace(readFile(t, path), "POSTGRES_PORT=5432", "POSTGRES_PORT=5433", 1)
	require.NoError(t, os.WriteFile(path, []byte(b), 0o644))
	a.ok("POST", "/api/service/reload", nil)

	sid := services(a)[0]["id"].(string)
	a.ok("PUT", "/api/service/"+sid, map[string]any{"name": "shop2"})

	assert.Contains(t, readFile(t, filepath.Join(dir, "shop2", ".env")), "POSTGRES_PORT=5433\n")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop2", ".env.example")), "POSTGRES_PORT=5432\n")
}
