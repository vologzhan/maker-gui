package controller_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/controller"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker/template"
)

// copySelf копирует backend и go.mod/go.sum maker-gui во временную папку
// (replace — на абсолютные пути) и возвращает API над копией.
func copySelf(t *testing.T) (*api, string) {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	dir := filepath.Join(t.TempDir(), "maker-gui")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.CopyFS(filepath.Join(dir, "backend"), os.DirFS(filepath.Join(root, "backend"))))

	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	require.NoError(t, err)
	mod = regexp.MustCompile(`=> \.\./`).ReplaceAll(mod, []byte("=> "+filepath.Dir(root)+"/"))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), mod, 0o644))
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0o644))

	tpl, err := template.New(os.DirFS(filepath.Join(root, "templates")), "maker")
	require.NoError(t, err)
	mak, err := maker.New(tpl, filepath.Dir(dir))
	require.NoError(t, err)
	server := echo.New()
	controller.New(server, models.TemplateSet{Name: "maker", Template: tpl, Node: mak, Only: "maker-gui"})

	return &api{t, server}, dir
}

func goBuild(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("go", "build", "./backend/...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build:\n%s", out)
}

// Контроллер maker-gui из нескольких слов, без endpoint и с endpoint-черновиком,
// а затем переименованный и с настоящим endpoint — maker-gui компилируется.
func TestSelfNewControllerBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает копию maker-gui")
	}
	a, dir := copySelf(t)
	sid := services(a)[0]["id"].(string)

	empty := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"id": empty, "name": "my_ctl"})
	withDraft := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+sid, map[string]any{"id": withDraft, "name": "other_ctl"})
	a.ok("POST", "/api/endpoint/controller/"+withDraft, map[string]any{"draft": true, "id": uuid.New().String(), "name": "run"})
	goBuild(t, dir)

	a.ok("PUT", "/api/controller/"+empty, map[string]any{"name": "my_ctl2", "path": "/api/my-ctl"})
	a.ok("POST", "/api/endpoint/controller/"+empty, map[string]any{"draft": true, "id": uuid.New().String(), "name": "get_all", "method": "GET"})
	goBuild(t, dir)
}
