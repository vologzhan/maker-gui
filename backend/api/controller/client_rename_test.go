package controller_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Переименование клиента (№32, №44): папка, пакет и поле clients меняются вместе, выбор — только у ключа .env.

func clientPath(a *api) string { return "/api/client/" + userServiceClient(a)["id"].(string) }

// renameClient — PUT клиента user-service с именем people и выбором actions записан.
func renameClient(a *api, actions map[string]string) {
	a.t.Helper()
	saved(a, clientPath(a), clientBody(userServiceClient(a), map[string]any{"name": "people"}), actions)
}

func orderFile(t *testing.T, dir, name string) string {
	t.Helper()
	return readFile(t, filepath.Join(dir, "order-service", name))
}

// Без выбора — строка ключа .env, файлы не тронуты; Keep — новая папка, прежние ключ и адрес, Rename — новый ключ,
// адрес каждого файла прежний.
func TestClientRename(t *testing.T) {
	for action, key := range map[string]string{"keep": "USER_SERVICE", "rename": "PEOPLE"} {
		t.Run(action, func(t *testing.T) {
			a, dir := clientOfUser(t, "+user/get")
			example := filepath.Join(dir, "order-service/.env.example")
			replaceInFile(t, example, "USER_SERVICE_URL=http://localhost:8080", "USER_SERVICE_URL=http://example")
			reload(a)
			id := userServiceClient(a)["id"]
			written := snapshot(t, dir)

			out := a.ok("PUT", clientPath(a), clientBody(userServiceClient(a), map[string]any{"name": "people"}))
			require.Len(t, linkedRows(t, out), 1)
			row := linkedRows(t, out)["USER_SERVICE_URL"]
			assert.Equal(t, []any{"env", "order-service", "PEOPLE_URL", "rename", []any{"rename", "keep"}, []any{id}},
				[]any{row["kind"], row["service"], row["new_name"], row["default"], row["actions"], row["causes"]})
			assert.Equal(t, written, snapshot(t, dir))

			renameClient(a, map[string]string{"USER_SERVICE_URL": action})
			assert.NoDirExists(t, filepath.Join(dir, "order-service/client/user-service"))
			assert.Contains(t, orderFile(t, dir, "client/people/client.go"), "package people\n")
			assert.Contains(t, orderFile(t, dir, "client/di.go"), "people.New(c.People)")
			assert.Contains(t, orderFile(t, dir, "util/env/viper.go"), `viper.GetString("`+key+`_URL")`)
			assert.Contains(t, orderFile(t, dir, ".env"), "\n"+key+"_URL=http://localhost:8080\n")
			assert.Contains(t, readFile(t, example), "\n"+key+"_URL=http://example\n")
			if action == "rename" {
				assert.NotContains(t, orderFile(t, dir, ".env"), "USER_SERVICE_URL")
			}
			goServiceBuild(t, filepath.Join(dir, "order-service"))

			check := func() {
				t.Helper()
				c := userServiceClient(a)
				assert.Equal(t, []any{"people", "people", "http://localhost:8080", false}, []any{c["name"], c["saved_name"], c["url"], c["draft"]})
				assert.Len(t, c["endpoints"], 1)
				assert.Empty(t, staleOf(a))
			}
			check()
			mustChoose(a, "+user/create")
			mustChoose(a, "-user/create")
			reload(a)
			check()
		})
	}
}

// Вместе с именем меняются и настройки; .env нет — он не появляется.
func TestClientRenameWithoutEnv(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	require.NoError(t, os.Remove(filepath.Join(dir, "order-service/.env")))
	reload(a)
	body := clientBody(userServiceClient(a), map[string]any{"name": "people", "url": "http://new", "timeout_ms": 7, "retries": 3})
	saved(a, clientPath(a), body, nil)
	assert.NoFileExists(t, filepath.Join(dir, "order-service/.env"))
	assert.Contains(t, orderFile(t, dir, ".env.example"), "\nPEOPLE_URL=http://new\n")
	reload(a)
	c := userServiceClient(a)
	assert.Equal(t, []any{"people", "http://new", 7.0, 3.0}, []any{c["name"], c["url"], c["timeout_ms"], c["retries"]})

	// нет и .env.example: ключ меняется только в коде
	require.NoError(t, os.Remove(filepath.Join(dir, "order-service/.env.example")))
	reload(a)
	c = userServiceClient(a)
	saved(a, clientPath(a), clientBody(c, map[string]any{"name": "users"}), nil)
	assert.Contains(t, orderFile(t, dir, "util/env/viper.go"), `viper.GetString("USERS_URL")`)
	assert.NoFileExists(t, filepath.Join(dir, "order-service/.env"))
}

// Новый ключ занят посторонней строкой или другим клиентом, или он уже такой — строка только с Keep.
func TestClientRenameKeyOnlyKeep(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	env := filepath.Join(dir, "order-service/.env")
	setEnv(t, env, readFile(t, env)+"PEOPLE_URL=http://foreign\n")
	reload(a)
	put := func(name string) map[string]any {
		return a.ok("PUT", clientPath(a), clientBody(userServiceClient(a), map[string]any{"name": name}))
	}
	row := linkedRows(t, put("people"))["USER_SERVICE_URL"]
	assert.Equal(t, []any{[]any{"keep"}, "keep", "PEOPLE_URL"}, []any{row["actions"], row["default"], row["new_name"]})
	renameClient(a, nil)
	assert.Contains(t, readFile(t, env), "\nPEOPLE_URL=http://foreign\n")
	assert.Contains(t, readFile(t, env), "\nUSER_SERVICE_URL=http://localhost:8080\n")

	// прежнее имя: ключ уже такой
	row = linkedRows(t, put("user-service"))["USER_SERVICE_URL"]
	assert.Equal(t, []any{[]any{"keep"}, "keep", ""}, []any{row["actions"], row["default"], row["new_name"]})

	// ключ USER_SERVICE остался у клиента people: ручной клиент с таким именем ключ занять не может
	owner := service(a, "order-service")["id"].(string)
	newNode(a, "/api/client/service/"+owner, map[string]any{"name": "breed", "url": "http://breed"})
	breed := byName(t, list(service(a, "order-service")["clients"]), "name", "breed")
	out := a.ok("PUT", "/api/client/"+breed["id"].(string), clientBody(breed, map[string]any{"name": "user-service"}))
	row = linkedRows(t, out)["BREED_URL"]
	assert.Equal(t, []any{[]any{"keep"}, "USER_SERVICE_URL"}, []any{row["actions"], row["new_name"]})
}

// Ошибки нового имени остаются в черновике без окна; когда имя освободилось, черновик ждёт выбора.
func TestClientRenameErrors(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	owner := service(a, "order-service")["id"].(string)
	newNode(a, "/api/client/service/"+owner, map[string]any{"name": "people", "url": "http://breed"})
	manual := byName(t, list(service(a, "order-service")["clients"]), "name", "people")
	written := snapshot(t, dir)
	for _, name := range []string{"", "type", "1c", "Bad", "people"} {
		out := a.ok("PUT", clientPath(a), clientBody(userServiceClient(a), map[string]any{"name": name}))
		assert.Nil(t, out["linked"], name)
		require.NotEmpty(t, out["errors"], name)
		assert.Equal(t, "name", list(out["errors"])[0]["name"], name)
	}
	assert.Equal(t, written, snapshot(t, dir))

	saved(a, "/api/client/"+manual["id"].(string), clientBody(manual, map[string]any{"name": "humans"}), nil)
	c := userServiceClient(a)
	errs := list(c["errors"])
	require.Len(t, errs, 1)
	assert.Equal(t, []any{"name", true}, []any{errs[0]["name"], errs[0]["confirm"]})
	assert.Equal(t, "user-service", c["saved_name"])
	renameClient(a, map[string]string{"USER_SERVICE_URL": "keep"})
	assert.Equal(t, false, userServiceClient(a)["draft"])
}

// Ручной клиент переименовывается так же; черновик его метода остаётся под ним.
func TestManualClientRename(t *testing.T) {
	a, dir, _ := manualClient(t)
	c := breedClient(a)
	draft := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+c["id"].(string), map[string]any{"id": draft, "name": "", "method": "GET", "draft": true})
	saved(a, "/api/client/"+c["id"].(string), clientBody(c, map[string]any{"name": "cats"}), nil)
	reload(a)
	c = byName(t, list(service(a, "shop")["clients"]), "name", "cats")
	assert.Len(t, c["endpoints"], 2)
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/.env")), "\nCATS_URL=http://localhost:9000\n")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/client/cats/request.go")), "package cats\n")
	goServiceBuild(t, filepath.Join(dir, "shop"))
}

// Файл изменён на диске — не записано ничего.
func TestClientRenameChangedOnDisk(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	path := filepath.Join(dir, "order-service/client/di.go")
	setEnv(t, path, readFile(t, path)+"\n// manual\n")
	written := snapshot(t, dir)
	code, _ := putLinked(a, clientPath(a), clientBody(userServiceClient(a), map[string]any{"name": "people"}), nil)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, written, snapshot(t, dir))
	assert.Equal(t, "user-service", userServiceClient(a)["saved_name"])
}

// Папка с новым именем клиента появилась на диске после чтения — ошибка имени, не записано ничего.
func TestClientRenameFolderExists(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	body := clientBody(userServiceClient(a), map[string]any{"name": "people"})
	require.NoError(t, os.Mkdir(filepath.Join(dir, "order-service/client/people"), 0o755))
	written := snapshot(t, dir)
	out := a.ok("PUT", clientPath(a), body)
	assert.Contains(t, fmt.Sprint(out["errors"]), "folder 'client/people' already exists")
	assert.Equal(t, written, snapshot(t, dir))
}
