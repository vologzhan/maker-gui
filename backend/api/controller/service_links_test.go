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

// Переименование и удаление сервиса меняет другие сервисы (№8, №12, №24, №36).

func servicePath(a *api, name string) string {
	a.t.Helper()
	return "/api/service/" + service(a, name)["id"].(string)
}

// linkedServices — user-service с таблицей user, клиент к нему и таблица order с колонками EK на user в
// order-service; миграции зафиксированы.
func linkedServices(t *testing.T) (*api, string) {
	t.Helper()
	a, dir := clientOfUser(t, "+user/get")
	newNode(a, "/api/entity/service/"+service(a, "user-service")["id"].(string), map[string]any{"name": "user"})
	orderId := newNode(a, "/api/entity/service/"+service(a, "order-service")["id"].(string), map[string]any{"name": "order"})
	for _, name := range []string{"user_id", "owner"} {
		newNode(a, "/api/attribute/entity/"+orderId, map[string]any{"name_db": name, "type": "ek", "ek_service": "user-service", "ek_table": "user"})
	}
	reload(a)
	return a, dir
}

func renameService(a *api, actions map[string]string) {
	a.t.Helper()
	saved(a, servicePath(a, "user-service"), map[string]any{"name": "people"}, actions)
}

// Ссылки EK и клиента следуют всегда, имя автоматического клиента и ключ .env — по выбору.
func TestServiceRename(t *testing.T) {
	for name, c := range map[string]struct {
		actions     map[string]string
		client, key string
	}{
		"rename":   {nil, "people", "PEOPLE"},
		"keep key": {map[string]string{"USER_SERVICE_URL": "keep"}, "people", "USER_SERVICE"},
		"keep":     {map[string]string{"user-service": "keep", "USER_SERVICE_URL": ""}, "user-service", "USER_SERVICE"},
	} {
		t.Run(name, func(t *testing.T) {
			a, dir := linkedServices(t)
			written := snapshot(t, dir)
			out := a.ok("PUT", servicePath(a, "user-service"), map[string]any{"name": "people"})
			rows := linkedRows(t, out)
			require.Len(t, rows, 2)
			client, env := rows["user-service"], rows["USER_SERVICE_URL"]
			assert.Equal(t, []any{"client", "order-service", "people", []any{"rename", "keep"}, "rename", []any{service(a, "user-service")["id"]}},
				[]any{client["kind"], client["service"], client["new_name"], client["actions"], client["default"], client["causes"]})
			assert.Equal(t, []any{"env", "PEOPLE_URL", []any{client["id"]}}, []any{env["kind"], env["new_name"], env["causes"]})
			assert.Equal(t, []string{"order-service: order.user_id: changed", "order-service: order.owner: changed"}, external(out))
			assert.Equal(t, written, snapshot(t, dir))

			renameService(a, c.actions)
			check := func() {
				t.Helper()
				node := byName(t, list(service(a, "order-service")["clients"]), "source", "people")
				assert.Equal(t, []any{c.client, service(a, "people")["id"], []any{}}, []any{node["saved_name"], node["source_id"], node["stale"]})
				for _, column := range []string{"user_id", "owner"} {
					col := attributeNamed(a, "order", column)
					assert.Equal(t, []any{"people", "user", []any{}}, []any{col["ek_service"], col["ek_table"], col["errors"]})
				}
			}
			check()
			noMigration(a, "order-service")
			reload(a)
			check()
			assert.NoDirExists(t, filepath.Join(dir, "user-service"))
			assert.Contains(t, orderFile(t, dir, "client/"+c.client+"/di.go"), "// maker:source=people\n")
			assert.Contains(t, orderFile(t, dir, "entity/order.go"), "ek=people|user|id")
			assert.Contains(t, orderFile(t, dir, ".env"), "\n"+c.key+"_URL=http://localhost:8080\n")
			goServiceBuild(t, filepath.Join(dir, "people"))
			goServiceBuild(t, filepath.Join(dir, "order-service"))
		})
	}
}

// Клиент с ручным именем и EK — только external: имени и ключа не спрашивают; старая версия не пишет ничего.
func TestServiceRenameManualClient(t *testing.T) {
	a, dir := linkedServices(t)
	saved(a, clientPath(a), clientBody(userServiceClient(a), map[string]any{"name": "accounts"}), nil)
	written := snapshot(t, dir)

	out := a.ok("PUT", servicePath(a, "user-service"), map[string]any{"name": "people", "version": "old", "choices": []any{}})
	assert.Empty(t, linkedRows(t, out))
	assert.Equal(t, []string{
		"order-service: order.user_id: changed", "order-service: order.owner: changed", "order-service: accounts: changed",
	}, external(out))
	assert.Equal(t, written, snapshot(t, dir))

	renameService(a, nil)
	c := byName(t, list(service(a, "order-service")["clients"]), "source", "people")
	assert.Equal(t, "accounts", c["name"])
	assert.Contains(t, orderFile(t, dir, ".env"), "\nACCOUNTS_URL=")
}

// Новое имя занято другим клиентом или не годится клиенту — только Keep, строки ключа нет.
func TestServiceRenameClientNameTaken(t *testing.T) {
	a, _ := linkedServices(t)
	newNode(a, "/api/client/service/"+service(a, "order-service")["id"].(string), map[string]any{"name": "people", "url": "http://x"})
	for _, name := range []string{"people", "vendor"} {
		rows := linkedRows(t, a.ok("PUT", servicePath(a, "user-service"), map[string]any{"name": name}))
		require.Len(t, rows, 1, name)
		assert.Equal(t, []any{[]any{"keep"}, "keep", name}, []any{rows["user-service"]["actions"], rows["user-service"]["default"], rows["user-service"]["new_name"]})
	}
	renameService(a, nil)
	assert.Equal(t, "user-service", byName(t, list(service(a, "order-service")["clients"]), "source", "people")["name"])
}

// Черновики EK и клиентов следуют за именем сервиса молча.
func TestServiceRenameDrafts(t *testing.T) {
	a, _ := linkedServices(t)
	orderId := entityIdNamed(a, "order")
	draft := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": draft, "name_db": "", "type": "ek", "ek_service": "user-service", "ek_table": "user", "draft": true})
	a.ok("PUT", clientPath(a), clientBody(userServiceClient(a), map[string]any{"retries": -1}))
	billing := newNode(a, "/api/service", map[string]any{"name": "billing"})
	code, out := createClient(a, billing, map[string]any{"name": "", "draft": true})
	require.Equal(t, http.StatusOK, code, "%v", out)
	// пустое имя в черновике постороннего записанного клиента остаётся
	newNode(a, "/api/client/service/"+billing, map[string]any{"name": "breed", "url": "http://x"})
	breed := byName(t, list(service(a, "billing")["clients"]), "name", "breed")
	a.ok("PUT", "/api/client/"+breed["id"].(string), clientBody(breed, map[string]any{"name": ""}))
	hr := newNode(a, "/api/service", map[string]any{"name": "hr"})
	newNode(a, "/api/entity/service/"+hr, map[string]any{"name": "team"})
	other := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": other, "name_db": "", "type": "ek", "ek_service": "hr", "ek_table": "team", "draft": true})

	assert.Len(t, external(a.ok("PUT", servicePath(a, "user-service"), map[string]any{"name": "people"})), 2)
	renameService(a, nil)
	assert.Equal(t, "people", attributeById(a, "order", draft)["ek_service"])
	assert.Equal(t, "hr", attributeById(a, "order", other)["ek_service"])
	c := byName(t, list(service(a, "order-service")["clients"]), "source", "people")
	assert.Equal(t, []any{"people", "people", -1.0}, []any{c["name"], c["saved_name"], c["retries"]})
	assert.Equal(t, "", byName(t, list(service(a, "billing")["clients"]), "saved_name", "breed")["name"])
	c = byName(t, list(service(a, "billing")["clients"]), "source", "people")
	assert.Equal(t, []any{"people", service(a, "people")["id"]}, []any{c["source"], c["source_id"]})
}

// Черновик имени, который записался бы в чужие сервисы сам, ждёт выбора с confirm.
func TestServiceRenameDraftWaits(t *testing.T) {
	a, _ := linkedServices(t)
	newNode(a, "/api/service", map[string]any{"name": "people"})
	a.ok("PUT", servicePath(a, "user-service"), map[string]any{"name": "people"})
	source := byName(t, services(a), "saved_name", "user-service")["id"].(string)
	other := byName(t, services(a), "saved_name", "people")["id"].(string)
	a.ok("PUT", "/api/service/"+other, map[string]any{"name": "bill"})

	s := byName(t, services(a), "id", source)
	require.Len(t, s["errors"], 1)
	err := list(s["errors"])[0]
	assert.Equal(t, []any{"name", "Other services will change: review the changes to save.", true}, []any{err["name"], err["message"], err["confirm"]})
	assert.Equal(t, "user-service", s["saved_name"])
	saved(a, "/api/service/"+source, map[string]any{"name": "people"}, nil)
	assert.Equal(t, "people", attributeNamed(a, "order", "owner")["ek_service"])
}

// Удаление сервиса (№8, №12): по каждой EK — выбор, клиент удаляется целиком.
func TestServiceDeleteLinked(t *testing.T) {
	a, dir := linkedServices(t)
	path := servicePath(a, "user-service")
	written := snapshot(t, dir)
	out := a.ok("DELETE", path, map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Len(t, rows, 2)
	for _, text := range []string{"order.user_id", "order.owner"} {
		assert.Equal(t, []any{"column", "order-service", []any{"unlink", "delete"}, "unlink"},
			[]any{rows[text]["kind"], rows[text]["service"], rows[text]["actions"], rows[text]["default"]})
	}
	assert.Equal(t, []string{"order-service: user-service: deleted"}, external(out))
	out = a.ok("DELETE", path, nil)
	assert.NotNil(t, out["linked"])
	assert.Equal(t, written, snapshot(t, dir))

	code, out := deleteLinked(a, path, map[string]string{"order.user_id": "unlink", "order.owner": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.NoDirExists(t, filepath.Join(dir, "user-service"))
	assert.NoDirExists(t, filepath.Join(dir, "order-service/client/user-service"))
	assert.NotContains(t, orderFile(t, dir, ".env"), "USER_SERVICE")
	assert.NotContains(t, orderFile(t, dir, "entity/order.go"), "ek=")
	check := func() {
		t.Helper()
		require.Len(t, services(a), 1)
		assert.Empty(t, service(a, "order-service")["clients"])
		assert.Equal(t, "int", attributeNamed(a, "order", "user_id")["type"])
		assert.NotContains(t, names(list(entityNamed(a, "order")["attributes"]), "name_db"), "owner")
	}
	check()
	up := migrationUp(a, service(a, "order-service")["id"].(string))
	assert.Contains(t, up, "DROP COLUMN owner")
	assert.NotContains(t, up, "user_id")
	reload(a)
	check()
	goServiceBuild(t, filepath.Join(dir, "order-service"))
}

// EK на таблицу, которой в сервисе уже нет, тоже в списке: с сервисом пропадает и она. EK на третий сервис не тронута.
func TestServiceDeleteStaleEk(t *testing.T) {
	a, dir := linkedServices(t)
	hr := newNode(a, "/api/service", map[string]any{"name": "hr"})
	newNode(a, "/api/entity/service/"+hr, map[string]any{"name": "user"})
	newNode(a, "/api/attribute/entity/"+entityIdNamed(a, "order"), map[string]any{"name_db": "boss", "type": "ek", "ek_service": "hr", "ek_table": "user"})
	replaceInFile(t, filepath.Join(dir, "order-service/entity/order.go"), "ek=user-service|user|id", "ek=user-service|gone|id")
	reload(a)

	code, out := deleteLinked(a, servicePath(a, "user-service"), map[string]string{"order.user_id": "unlink", "order.owner": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.Nil(t, out["linked"])
	src := orderFile(t, dir, "entity/order.go")
	assert.NotContains(t, src, "ek=user-service")
	assert.Contains(t, src, "ek=hr|user|id")
	noMigration(a, "order-service")
}

// Черновики EK: разрыв даёт тип PK прежней цели, удаление — черновика нет; черновик сервиса уходит вместе с ним.
func TestServiceDeleteDrafts(t *testing.T) {
	a := ekLinked(t, t.TempDir())
	a.ok("PUT", pkPath(a, "user", "id"), uuidPk())
	saved(a, pkPath(a, "user", "id"), uuidPk(), nil)
	orderId := entityIdNamed(a, "order")
	draft := func(table string) string {
		id := uuid.New().String()
		a.ok("POST", "/api/attribute/entity/"+orderId, map[string]any{"id": id, "name_db": "", "type": "ek", "ek_service": "shop", "ek_table": table, "draft": true})
		return id
	}
	unlinked, deleted := draft("user"), draft("user")
	path := servicePath(a, "shop")
	a.ok("PUT", path, map[string]any{"name": ""})

	out := a.ok("DELETE", path, map[string]any{"preview": true})["linked"].(map[string]any)
	choices := []map[string]any{{"id": unlinked, "action": "unlink"}, {"id": deleted, "action": "delete"}}
	require.Len(t, out["links"], 2)
	a.ok("DELETE", path, map[string]any{"version": out["version"], "choices": choices})
	require.Len(t, services(a), 1)
	assert.Equal(t, []any{"uuid", ""}, []any{attributeById(a, "order", unlinked)["type"], attributeById(a, "order", unlinked)["ek_service"]})
	assert.Nil(t, attributeById(a, "order", deleted))
}

// Файл другого сервиса изменён на диске — не записано ничего; повтор после перечитывания проходит.
func TestServiceLinkedChangedOnDisk(t *testing.T) {
	for name, edit := range map[string]func(a *api) (int, map[string]any){
		"rename": func(a *api) (int, map[string]any) {
			return putLinked(a, servicePath(a, "user-service"), map[string]any{"name": "people"}, nil)
		},
		"delete": func(a *api) (int, map[string]any) {
			return deleteLinked(a, servicePath(a, "user-service"), map[string]string{"order.user_id": "unlink", "order.owner": "unlink"})
		},
	} {
		for _, file := range []string{"entity/order.go", "client/user-service/di.go"} {
			t.Run(name+" "+file, func(t *testing.T) {
				a, dir := linkedServices(t)
				services(a)
				path := filepath.Join(dir, "order-service", file)
				require.NoError(t, os.WriteFile(path, []byte(readFile(t, path)+"\n// manual\n"), 0o644))
				written := snapshot(t, dir)
				code, out := edit(a)
				assert.GreaterOrEqual(t, code, http.StatusBadRequest)
				assert.Contains(t, fmt.Sprint(out), "changed")
				assert.Equal(t, written, snapshot(t, dir))
				noMigration(a, "order-service")
				require.Len(t, services(a), 2)

				if name == "delete" {
					a.ok("PUT", "/api/service/"+byName(t, services(a), "saved_name", "order-service")["id"].(string), map[string]any{"name": "order-service"})
				}
				code, out = edit(a)
				assert.Equal(t, http.StatusOK, code, "%v", out)
			})
		}
	}
}

// Второй из сервисов не записался: сам сервис цел, повтор доводит удаление до конца.
func TestServiceDeleteRetry(t *testing.T) {
	a, dir := linkedServices(t)
	billing := newNode(a, "/api/service", map[string]any{"name": "billing"})
	code, out := createClient(a, billing, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	locked := filepath.Join(dir, "billing/client/user-service")
	require.NoError(t, os.Chmod(locked, 0o555))
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	source := snapshot(t, filepath.Join(dir, "user-service"))
	code, _ = deleteLinked(a, servicePath(a, "user-service"), map[string]string{"order.user_id": "unlink", "order.owner": "unlink"})
	require.NotEqual(t, http.StatusOK, code)
	assert.NoDirExists(t, filepath.Join(dir, "order-service/client/user-service"))
	assert.Equal(t, source, snapshot(t, filepath.Join(dir, "user-service")))

	require.NoError(t, os.Chmod(locked, 0o755))
	assert.Empty(t, service(a, "order-service")["clients"])
	code, out = deleteLinked(a, servicePath(a, "user-service"), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.NoDirExists(t, filepath.Join(dir, "user-service"))
	assert.Empty(t, service(a, "billing")["clients"])
}

// Сервис без связей с другими переименовывается и удаляется без окна; preview ничего не удаляет.
func TestServiceWithoutLinks(t *testing.T) {
	a, dir := linkedServices(t)
	path := servicePath(a, "order-service")
	out := a.ok("PUT", path, map[string]any{"name": "orders"})
	assert.Equal(t, noLinks, out)
	out = a.ok("DELETE", path, map[string]any{"preview": true})
	assert.Equal(t, "", out["linked"].(map[string]any)["version"])
	assert.DirExists(t, filepath.Join(dir, "orders"))
	assert.Nil(t, a.ok("DELETE", path, nil)["linked"])
	assert.NoDirExists(t, filepath.Join(dir, "orders"))

	draft := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": draft, "name": "", "draft": true})
	a.ok("DELETE", "/api/service/"+draft, map[string]any{"preview": true})
	assert.Len(t, services(a), 2)
	a.ok("DELETE", "/api/service/"+draft, nil)
	assert.Len(t, services(a), 1)
	code, _ := a.do("DELETE", "/api/service/"+draft, nil)
	assert.Equal(t, http.StatusNotFound, code)
}

// Сбой записи другого сервиса при переименовании: источник ещё прежний, повтор доводит дело до конца.
func TestServiceRenameRetry(t *testing.T) {
	for name, locked := range map[string]string{
		"папка клиента": "billing/client", "файл клиента": "billing/client/user-service/di.go", "di.go клиентов": "billing/client/di.go",
		"сам источник": ".",
	} {
		t.Run(name, func(t *testing.T) {
			a, dir := linkedServices(t)
			code, out := createClient(a, newNode(a, "/api/service", map[string]any{"name": "billing"}), nil)
			require.Equal(t, http.StatusOK, code, "%v", out)
			path := filepath.Join(dir, locked)
			info, err := os.Stat(path)
			require.NoError(t, err)
			unlock := func() { _ = os.Chmod(path, info.Mode()) }
			require.NoError(t, os.Chmod(path, info.Mode()&^0o222))
			t.Cleanup(unlock)
			source := snapshot(t, filepath.Join(dir, "user-service"))

			code, out = putLinked(a, servicePath(a, "user-service"), map[string]any{"name": "people"}, nil)
			assert.False(t, code == http.StatusOK && len(list(out["errors"])) == 0, "%v", out)
			assert.Equal(t, source, snapshot(t, filepath.Join(dir, "user-service")))

			unlock()
			id := byName(t, services(a), "saved_name", "user-service")["id"].(string)
			if out := a.ok("PUT", "/api/service/"+id, map[string]any{"name": "people"}); out["linked"] != nil {
				saved(a, "/api/service/"+id, map[string]any{"name": "people"}, nil)
			}
			reload(a)
			for _, owner := range []string{"order-service", "billing"} {
				clients := list(service(a, owner)["clients"])
				require.Len(t, clients, 1, owner)
				assert.Equal(t, []any{"people", "people", []any{}}, []any{clients[0]["name"], clients[0]["source"], clients[0]["stale"]}, owner)
			}
			assert.Equal(t, "people", attributeNamed(a, "order", "owner")["ek_service"])
			assert.NoDirExists(t, filepath.Join(dir, "user-service"))
			goServiceBuild(t, filepath.Join(dir, "billing"))
		})
	}
}

// Папка с новым именем сервиса появилась на диске после чтения — ошибка имени, не записано ничего.
func TestServiceRenameFolderExists(t *testing.T) {
	a, dir := linkedServices(t)
	services(a)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "people"), 0o755))
	written := snapshot(t, dir)
	_, out := putLinked(a, servicePath(a, "user-service"), map[string]any{"name": "people"}, nil)
	assert.Contains(t, fmt.Sprint(out["errors"]), "folder 'people' already exists")
	assert.Equal(t, written, snapshot(t, dir))
}

// Папка client/<новое имя> появилась на диске после чтения: имя клиента занято, его оставляют прежним.
func TestServiceRenameClientFolderExists(t *testing.T) {
	a, dir := linkedServices(t)
	services(a)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "order-service/client/people"), 0o755))
	rows := linkedRows(t, a.ok("PUT", servicePath(a, "user-service"), map[string]any{"name": "people"}))
	require.Len(t, rows, 1)
	assert.Equal(t, []any{"keep"}, rows["user-service"]["actions"])
	renameService(a, nil)
	assert.Equal(t, "user-service", byName(t, list(service(a, "order-service")["clients"]), "source", "people")["name"])
	assert.Equal(t, "people", attributeNamed(a, "order", "owner")["ek_service"])
}

// В другом сервисе только клиент или только EK — он тоже записан.
func TestServiceRenameSingleLink(t *testing.T) {
	a, _ := clientOfUser(t, "+user/get")
	renameService(a, nil)
	reload(a)
	assert.Equal(t, "people", list(service(a, "order-service")["clients"])[0]["source"])

	a = ekLinked(t, t.TempDir(), "owner")
	saved(a, servicePath(a, "shop"), map[string]any{"name": "store"}, nil)
	reload(a)
	assert.Equal(t, "store", attributeNamed(a, "order", "owner")["ek_service"])
}

// Клиент к удалённому сервису забыт вместе со своим черновиком.
func TestServiceDeleteForgetsClient(t *testing.T) {
	a, _ := clientOfUser(t, "+user/get")
	path := clientPath(a)
	a.ok("PUT", path, clientBody(userServiceClient(a), map[string]any{"retries": -1}))
	code, out := deleteLinked(a, servicePath(a, "user-service"), nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Empty(t, service(a, "order-service")["clients"])
	code, _ = a.do("DELETE", path, nil)
	assert.Equal(t, http.StatusNotFound, code)
}

// Вписанный руками клиент к самому себе — не связь с другим сервисом: окна нет.
func TestServiceWithoutLinksSelfClient(t *testing.T) {
	a, dir := clientOfUser(t, "+user/get")
	replaceInFile(t, filepath.Join(dir, "order-service/client/user-service/di.go"), "maker:source=user-service", "maker:source=order-service")
	reload(a)
	assert.Equal(t, noLinks, a.ok("PUT", servicePath(a, "order-service"), map[string]any{"name": "orders"}))
}
