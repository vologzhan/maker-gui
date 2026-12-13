package controller_test

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

// copySelf копирует backend maker-gui (с go.mod и go.sum) во временную папку
// (replace — на абсолютные пути) и возвращает API над копией.
func copySelf(t *testing.T) (*api, string) {
	t.Helper()
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	dir := filepath.Join(t.TempDir(), "maker-gui")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.CopyFS(filepath.Join(dir, "backend"), os.DirFS(filepath.Join(root, "backend"))))

	goMod := filepath.Join(dir, "backend", "go.mod")
	mod, err := os.ReadFile(goMod)
	require.NoError(t, err)
	mod = regexp.MustCompile(`=> \.\./\.\./`).ReplaceAll(mod, []byte("=> "+filepath.Dir(root)+"/"))
	require.NoError(t, os.WriteFile(goMod, mod, 0o644))

	api := filepath.Join("frontend", "src", "api")
	require.NoError(t, os.CopyFS(filepath.Join(dir, api), os.DirFS(filepath.Join(root, api))))

	return newOnlyAPI(t, dir), dir
}

func goBuild(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = filepath.Join(dir, "backend")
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

var regenerate = flag.Bool("regenerate", false, "перезаписать Go- и TS-файлы API самого maker-gui")

// Код API maker-gui — вывод шаблонов: maker пересчитывает значения своих endpoint и полей, и запись не
// меняет ни одного файла. Расхождение после ручной правки Go исправляет запуск с -regenerate.
func TestSelfIsTemplateOutput(t *testing.T) {
	if *regenerate {
		root, err := filepath.Abs("../../..")
		require.NoError(t, err)
		rewriteSelf(t, root)
	}
	_, dir := copySelf(t)
	before := snapshot(t, dir)
	rewriteSelf(t, dir)
	for path, text := range snapshot(t, dir) {
		assert.Equal(t, before[path], text, path)
	}
}

// rewriteSelf записывает заново все выводимые значения endpoint и полей maker-gui в папке dir.
func rewriteSelf(t *testing.T, dir string) {
	t.Helper()
	root := newRepositories(t, "maker", selfSet(dir), filepath.Dir(dir)).Roots()[0]
	svcs, err := root.Services()
	require.NoError(t, err)
	require.Len(t, svcs, 1)

	for _, section := range models.Sections {
		dtos, err := svcs[0].Dtos(section)
		require.NoError(t, err)
		for _, d := range dtos {
			fields, err := d.Fields()
			require.NoError(t, err)
			for _, f := range fields {
				v, err := f.Values()
				require.NoError(t, err)
				require.NoError(t, f.Update(v))
			}
		}
	}
	controllers, err := svcs[0].Controllers()
	require.NoError(t, err)
	for _, c := range controllers {
		endpoints, err := c.Endpoints()
		require.NoError(t, err)
		for _, e := range endpoints {
			v, err := e.Values()
			require.NoError(t, err)
			require.NoError(t, e.Update(v))
		}
	}
	require.NoError(t, svcs[0].Flush())
}
