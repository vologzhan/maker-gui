package controller_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeDocker кладёт первым в PATH скрипт docker: он пишет свои аргументы в calls
// и выполняет body. Возвращает путь к файлу calls.
func fakeDocker(t *testing.T, body string) string {
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls")
	script := "#!/bin/sh\necho \"$@\" >> " + calls + "\n" + body + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "docker"), []byte(script), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return calls
}

// newComposeService — сервис shop; шаблон go кладёт docker-compose.yaml,
// без withCompose файл удаляется.
func newComposeService(t *testing.T, withCompose bool) (*api, string) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	compose := filepath.Join(dir, "shop", "docker-compose.yaml")
	require.FileExists(t, compose)
	if !withCompose {
		require.NoError(t, os.Remove(compose))
	}
	return a, sid
}

func TestContainersListsComposePs(t *testing.T) {
	calls := fakeDocker(t, "printf 'shop-db-1\\tUp 5 seconds\\t0.0.0.0:5433->5432/tcp\\nshop-app-1\\tExited (1) 2 minutes ago\\t\\n'")
	a, sid := newComposeService(t, true)

	out := a.ok("GET", "/api/service/"+sid+"/containers", nil)
	assert.Equal(t, true, out["has_compose"])
	assert.Equal(t, []any{
		map[string]any{"name": "shop-db-1", "status": "Up 5 seconds", "ports": "0.0.0.0:5433->5432/tcp"},
		map[string]any{"name": "shop-app-1", "status": "Exited (1) 2 minutes ago", "ports": ""},
	}, out["containers"])

	log, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Contains(t, string(log), "compose ps --all --format {{.Name}}\t{{.Status}}\t{{.Ports}}", "все контейнеры со статусом (FAQ 16, 16.1)")
}

func TestContainersWithoutComposeSkipsDocker(t *testing.T) {
	calls := fakeDocker(t, "exit 1")
	a, sid := newComposeService(t, false)

	out := a.ok("GET", "/api/service/"+sid+"/containers", nil)
	assert.Equal(t, false, out["has_compose"])
	assert.Equal(t, []any{}, out["containers"])
	assert.NoFileExists(t, calls, "docker не вызывался")
}

func TestContainersPsFailure(t *testing.T) {
	fakeDocker(t, "echo 'Cannot connect to the Docker daemon'; exit 1")
	a, sid := newComposeService(t, true)

	code, out := a.do("GET", "/api/service/"+sid+"/containers", nil)
	assert.Equal(t, 422, code, "%v", out)
	assert.Contains(t, out["message"], "Cannot connect to the Docker daemon")
}

func TestComposeUpFailure(t *testing.T) {
	fakeDocker(t, "echo 'invalid hostPort: 85433' >&2; exit 1")
	a, sid := newComposeService(t, true)

	code, out := a.do("POST", "/api/service/"+sid+"/compose-up", nil)
	assert.Equal(t, 422, code, "%v", out)
	assert.Contains(t, out["message"], "invalid hostPort: 85433")
}

func TestComposeUpSuccess(t *testing.T) {
	calls := fakeDocker(t, "echo started")
	a, sid := newComposeService(t, true)

	a.ok("POST", "/api/service/"+sid+"/compose-up", nil)

	log, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Equal(t, "compose up -d --wait\n", string(log))
}

// Пока идёт `up -d`, общий мьютекс отпущен: дерево отдаётся другим запросам (решение 2).
func TestComposeUpDoesNotBlockTree(t *testing.T) {
	release := filepath.Join(t.TempDir(), "release")
	calls := fakeDocker(t, "while [ ! -f "+release+" ]; do sleep 0.05; done")
	a, sid := newComposeService(t, true)

	up := make(chan int, 1)
	go func() {
		code, _ := a.do("POST", "/api/service/"+sid+"/compose-up", nil)
		up <- code
	}()
	require.Eventually(t, func() bool {
		_, err := os.Stat(calls)
		return err == nil
	}, 5*time.Second, 10*time.Millisecond, "docker compose up запущен")

	tree := make(chan int, 1)
	go func() {
		code, _ := a.do("GET", "/api/tree", nil)
		tree <- code
	}()
	select {
	case code := <-tree:
		assert.Equal(t, 200, code)
	case <-time.After(5 * time.Second):
		t.Error("дерево ждёт docker compose up")
	}

	require.NoError(t, os.WriteFile(release, nil, 0o644))
	assert.Equal(t, 200, <-up)
}

func TestComposeUpWithoutCompose(t *testing.T) {
	calls := fakeDocker(t, "exit 0")
	a, sid := newComposeService(t, false)

	code, out := a.do("POST", "/api/service/"+sid+"/compose-up", nil)
	assert.Equal(t, 422, code, "%v", out)
	assert.Contains(t, out["message"], "docker-compose.yaml")
	assert.NoFileExists(t, calls)
}

func TestComposeDownSuccess(t *testing.T) {
	calls := fakeDocker(t, "echo stopped")
	a, sid := newComposeService(t, true)

	a.ok("POST", "/api/service/"+sid+"/compose-down", nil)

	log, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Equal(t, "compose down\n", string(log), "без -v: volumes сохраняются (FAQ 7)")
}

func TestComposeDownFailure(t *testing.T) {
	fakeDocker(t, "echo 'no such network' >&2; exit 1")
	a, sid := newComposeService(t, true)

	code, out := a.do("POST", "/api/service/"+sid+"/compose-down", nil)
	assert.Equal(t, 422, code, "%v", out)
	assert.Contains(t, out["message"], "no such network")
}

func TestComposeDownWithoutCompose(t *testing.T) {
	calls := fakeDocker(t, "exit 0")
	a, sid := newComposeService(t, false)

	code, out := a.do("POST", "/api/service/"+sid+"/compose-down", nil)
	assert.Equal(t, 422, code, "%v", out)
	assert.Contains(t, out["message"], "docker-compose.yaml")
	assert.NoFileExists(t, calls, "docker не вызывался")
}

// Флаг has_docker в дереве: есть ли docker-compose.yaml в папке сервиса.
func TestTreeHasDocker(t *testing.T) {
	for _, withCompose := range []bool{true, false} {
		a, _ := newComposeService(t, withCompose)
		assert.Equal(t, withCompose, services(a)[0]["has_docker"])
	}
}
