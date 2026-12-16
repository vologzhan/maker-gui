package models_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker/template"
)

func readTemplate(t *testing.T, name, dir string) *maker.Node {
	t.Helper()
	root, err := maker.New(loadTemplate(t, name), dir)
	require.NoError(t, err)
	return root
}

func loadTemplate(t *testing.T, name string) *template.Namespace {
	t.Helper()
	tpl, err := template.New(os.DirFS("../../templates"), name)
	require.NoError(t, err)
	return tpl
}

func create(t *testing.T, parent *maker.Node, nspace string, values map[string]string) *maker.Node {
	t.Helper()
	n, err := parent.CreateChild(nspace, uuid.New(), values)
	require.NoError(t, err)
	return n
}

func child(t *testing.T, parent *maker.Node, nspace, name string) *maker.Node {
	t.Helper()
	children, err := parent.Children(nspace)
	require.NoError(t, err)
	for _, ch := range children {
		if ch.ValueString("name") == name {
			return ch
		}
	}
	t.Fatalf("%s %q not found", nspace, name)
	return nil
}

// values — значения дочерних узлов в порядке кода, только перечисленные ключи.
func values(t *testing.T, parent *maker.Node, nspace string, keys ...string) []map[string]string {
	t.Helper()
	children, err := parent.Children(nspace)
	require.NoError(t, err)
	out := []map[string]string{}
	for _, ch := range children {
		v := map[string]string{}
		for _, k := range keys {
			v[k] = ch.ValueString(k)
		}
		out = append(out, v)
	}
	return out
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

// layout — где в сервисе shop лежат файлы api, если он создан по шаблону name.
type layout struct{ template, goRoot, module string }

var layouts = []layout{
	{"go", "shop", "github.com/vologzhan/shop"},
	{"maker", "shop/backend", "github.com/vologzhan/shop"},
}

const todoBody = "\tpanic(\"implement me\") // todo"

func factoryBody(dto string) string { return "\treturn &" + dto + "{}" }

func newShopNode(t *testing.T, root *maker.Node, module string) *maker.Node {
	t.Helper()
	return create(t, root, "service", map[string]string{"name": "shop", "module": module})
}

func reread(t *testing.T, l layout, dir string) *maker.Node {
	t.Helper()
	return child(t, readTemplate(t, l.template, dir), "service", "shop")
}

// assertFiles сверяет файлы целиком: путь от dir → содержимое.
func assertFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for path, want := range files {
		assert.Equal(t, want, read(t, filepath.Join(dir, path)), path)
	}
}

func lines(s ...string) string { return strings.Join(s, "\n") + "\n" }

// Группа с Dto, object-полем и endpoint с Request и без Response: файлы обоих шаблонов целиком,
// после перечитывания значения узлов те же.
func TestTemplateApi(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir := t.TempDir()
			root := readTemplate(t, l.template, dir)
			service := newShopNode(t, root, l.module)

			user := create(t, service, "request", map[string]string{"name": "user_profile"})
			createDto := create(t, user, "dto", map[string]string{"name": "user_create", "factory_body": factoryBody("UserCreate")})
			create(t, createDto, "field", map[string]string{"name": "id", "type_go": "uuid.UUID", "type_ts": "types.Uuid", "tags": `path:"id" json:"-"`, "source_ts": "path"})
			create(t, createDto, "field", map[string]string{"name": "title", "type_go": "string", "type_ts": "string", "optional": "1", "tags": `header:"X-Title" json:"title"`, "source_ts": "header:X-Title"})
			create(t, createDto, "field", map[string]string{"name": "address", "type_go": "Address", "type_ts": "request.Address", "array": "1", "tags": `json:"address"`, "source_ts": "body"})
			address := create(t, user, "dto", map[string]string{"name": "address", "factory_body": factoryBody("Address")})
			create(t, address, "field", map[string]string{"name": "city", "type_go": "string", "type_ts": "string", "tags": `json:"-"`, "source_ts": "none"})

			item := create(t, service, "response", map[string]string{"name": "user"})
			view := create(t, item, "dto", map[string]string{"name": "user_view", "factory_body": factoryBody("UserView")})
			create(t, view, "field", map[string]string{"name": "created_at", "type_go": "time.Time", "type_ts": "types.Time", "array": "1", "optional": "1", "tags": `json:"created_at"`})

			ctl := create(t, service, "controller", map[string]string{"name": "user", "path": "/api/user", "has_endpoints": "1"})
			create(t, ctl, "endpoint", map[string]string{
				"name": "create", "method": "Post", "path": "/:id",
				"request": "request.UserCreate", "response": "http.Empty", "body": "\treturn nil, nil",
				"has_request": "1", "request_ts": "UserCreate", "response_ts": "void",
			})
			create(t, ctl, "endpoint", map[string]string{
				"name": "get_all", "method": "Get", "path": "",
				"request": "http.Empty", "response": "response.UserView",
				"request_ts": "", "response_ts": "response.UserView",
			})
			require.NoError(t, root.Flush())

			module := l.module
			api := filepath.Join(l.goRoot, "api")
			assertFiles(t, dir, map[string]string{
				filepath.Join(api, "request/userProfile.go"): lines(
					"package request", "",
					`import "github.com/google/uuid"`, "",
					"type UserCreate struct {",
					"\tId      uuid.UUID `path:\"id\" json:\"-\"`",
					"\tTitle   *string   `header:\"X-Title\" json:\"title\"`",
					"\tAddress []Address `json:\"address\"`",
					"}", "",
					"type Address struct {",
					"\tCity string `json:\"-\"`",
					"}"),
				filepath.Join(api, "request/userProfile_factory.go"): lines(
					"package request", "",
					"func NewUserCreate() *UserCreate {", "\treturn &UserCreate{}", "}", "",
					"func NewAddress() *Address {", "\treturn &Address{}", "}"),
				filepath.Join(api, "response/user.go"): lines(
					"package response", "",
					`import "time"`, "",
					"type UserView struct {",
					"\tCreatedAt *[]time.Time `json:\"created_at\"`",
					"}"),
				filepath.Join(api, "response/user_factory.go"): lines(
					"package response", "",
					"func NewUserView() *UserView {", "\treturn &UserView{}", "}"),
				filepath.Join(api, "controller/di.go"): lines(
					"package controller", "",
					"import (",
					"\t\"github.com/labstack/echo/v4\"",
					"\tuser \""+module+"/api/controller/user\"",
					"\t\""+module+"/repository\"",
					")", "",
					"func New(server *echo.Echo, rep *repository.Repositories) {",
					"\tuser.New(server, rep)",
					"}"),
				filepath.Join(api, "controller/user/di.go"): lines(
					"package user", "",
					"import (",
					"\t\"github.com/labstack/echo/v4\"",
					"\t\""+module+"/repository\"",
					"\t\""+module+"/util/http\"",
					")", "",
					"func New(server *echo.Echo, rep *repository.Repositories) {",
					"\tg := server.Group(\"/api/user\")", "",
					"\thttp.Add(g, http.MethodPost, \"/:id\", (&Create{ /* todo di */ }).Handle)",
					"\thttp.Add(g, http.MethodGet, \"\", (&GetAll{ /* todo di */ }).Handle)",
					"}"),
				filepath.Join(api, "controller/user/create.go"): lines(
					"package user", "",
					"import (",
					"\t\"context\"", "",
					"\t\""+module+"/api/request\"",
					"\t\""+module+"/util/http\"",
					")", "",
					"type Create struct {", "\t// todo di", "}", "",
					"func (c *Create) Handle(ctx context.Context, req request.UserCreate) (*http.Empty, error) {",
					"\treturn nil, nil",
					"}"),
				filepath.Join(api, "controller/user/get-all.go"): lines(
					"package user", "",
					"import (",
					"\t\"context\"", "",
					"\t\""+module+"/api/response\"",
					"\t\""+module+"/util/http\"",
					")", "",
					"type GetAll struct {", "\t// todo di", "}", "",
					"func (c *GetAll) Handle(ctx context.Context, req http.Empty) (*response.UserView, error) {",
					todoBody,
					"}"),
			})
			assert.True(t, strings.HasPrefix(read(t, filepath.Join(dir, l.goRoot, "go.mod")), "module "+module+"\n"))
			if l.template == "maker" {
				assertFiles(t, filepath.Join(dir, "shop/frontend/src/api"), map[string]string{
					"request/userProfile.ts": lines(
						"import type { Sources } from '../http'",
						"import type * as types from '../types'",
						"import type * as request from '.'", "",
						"export type UserCreate = {",
						"  id: types.Uuid", "  title?: string", "  address: request.Address[]",
						"}", "",
						"export const UserCreate: Sources<UserCreate> = {",
						"  id: 'path',", "  title: 'header:X-Title',", "  address: 'body',",
						"}", "",
						"export type Address = {", "  city: string", "}", "",
						"export const Address: Sources<Address> = {", "  city: 'none',", "}", ""),
					"request/index.ts": lines("export * from './userProfile'"),
					"response/user.ts": lines(
						"import type * as types from '../types'",
						"import type * as response from '.'", "",
						"export type UserView = {", "  created_at: types.Time[] | null", "}", ""),
					"response/index.ts": lines("export * from './user'"),
					"controller/user.ts": lines(
						"import { call } from '../http'",
						"import * as request from '../request'",
						"import type * as response from '../response'", "",
						"export const user = {",
						"  create: (req: request.UserCreate) => call<void>('Post', '/api/user' + '/:id', req, request.UserCreate),",
						"  getAll: () => call<response.UserView>('Get', '/api/user' + ''),",
						"}"),
				})
			}

			// перечитать — значения узлов те же
			service = reread(t, l, dir)
			assert.Equal(t, []map[string]string{{"name": "userProfile"}}, values(t, service, "request", "name"), "factory — не группа")
			assert.Equal(t, []map[string]string{{"name": "user"}}, values(t, service, "response", "name"))
			user = child(t, service, "request", "userProfile")
			assert.Equal(t, []map[string]string{
				{"name": "UserCreate", "factory_params": "", "factory_body": factoryBody("UserCreate")},
				{"name": "Address", "factory_params": "", "factory_body": factoryBody("Address")},
			}, values(t, user, "dto", "name", "factory_params", "factory_body"))
			fieldKeys := []string{"name", "type_go", "array", "optional", "tags"}
			assert.Equal(t, []map[string]string{
				{"name": "Id", "type_go": "uuid.UUID", "array": "", "optional": "", "tags": `path:"id" json:"-"`},
				{"name": "Title", "type_go": "string", "array": "", "optional": "1", "tags": `header:"X-Title" json:"title"`},
				{"name": "Address", "type_go": "Address", "array": "1", "optional": "", "tags": `json:"address"`},
			}, values(t, child(t, user, "dto", "UserCreate"), "field", fieldKeys...))
			assert.Equal(t, []map[string]string{
				{"name": "CreatedAt", "type_go": "time.Time", "array": "1", "optional": "1", "tags": `json:"created_at"`},
			}, values(t, child(t, child(t, service, "response", "user"), "dto", "UserView"), "field", fieldKeys...))
			assert.Equal(t, []map[string]string{
				{"name": "Create", "method": "Post", "path": "/:id", "request": "request.UserCreate", "response": "http.Empty", "body": "\treturn nil, nil"},
				{"name": "GetAll", "method": "Get", "path": "", "request": "http.Empty", "response": "response.UserView", "body": todoBody},
			}, values(t, child(t, service, "controller", "user"), "endpoint", "name", "method", "path", "request", "response", "body"))
			assert.Equal(t, module, service.ValueString("module"))
		})
	}
}

// Пустая группа пишет оба файла и читается обратно (№24).
func TestTemplateEmptyFile(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir := t.TempDir()
			root := readTemplate(t, l.template, dir)
			service := newShopNode(t, root, l.module)
			for _, section := range []string{"request", "response"} {
				create(t, service, section, map[string]string{"name": "user"})
			}
			require.NoError(t, root.Flush())

			for _, section := range []string{"request", "response"} {
				base := filepath.Join(l.goRoot, "api", section)
				assertFiles(t, dir, map[string]string{
					filepath.Join(base, "user.go"):         lines("package " + section),
					filepath.Join(base, "user_factory.go"): lines("package " + section),
				})
				assert.Equal(t, []map[string]string{{"name": "user"}}, values(t, reread(t, l, dir), section, "name"))
			}

			// в прочитанную пустую группу добавляется Dto
			service = reread(t, l, dir)
			create(t, child(t, service, "response", "user"), "dto", map[string]string{"name": "user_view", "factory_body": factoryBody("UserView")})
			require.NoError(t, service.Flush())
			assertFiles(t, dir, map[string]string{
				filepath.Join(l.goRoot, "api/response/user.go"): lines("package response", "", "type UserView struct {", "}"),
				filepath.Join(l.goRoot, "api/response/user_factory.go"): lines("package response", "",
					"func NewUserView() *UserView {", "\treturn &UserView{}", "}"),
			})
		})
	}
}

// Параметры и тело фабрики, написанные человеком, переживают перечитывание и правку Dto.
func TestTemplateHandwrittenFactory(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir := t.TempDir()
			root := readTemplate(t, l.template, dir)
			user := create(t, newShopNode(t, root, l.module), "response", map[string]string{"name": "user"})
			for _, name := range []string{"user_view", "user_list"} {
				create(t, user, "dto", map[string]string{"name": name, "factory_body": "\treturn nil"})
			}
			require.NoError(t, root.Flush())

			params := "e *entity.User, path string, f func(a, b int) (*int, error)"
			body := "\tif e == nil {\n\t\treturn nil\n\t}\n\n\t// a/b\n\treturn &UserView{}"
			path := filepath.Join(dir, l.goRoot, "api/response/user_factory.go")
			manual := strings.Replace(read(t, path), "NewUserView() *UserView {\n\treturn nil", "NewUserView("+params+") *UserView {\n"+body, 1)
			require.Contains(t, manual, body)
			require.NoError(t, os.WriteFile(path, []byte(manual), 0o644))

			service := reread(t, l, dir)
			user = child(t, service, "response", "user")
			want := []map[string]string{
				{"name": "UserView", "factory_params": params, "factory_body": body},
				{"name": "UserList", "factory_params": "", "factory_body": "\treturn nil"},
			}
			assert.Equal(t, want, values(t, user, "dto", "name", "factory_params", "factory_body"))

			require.NoError(t, child(t, user, "dto", "UserView").SetValues(map[string]string{"name": "user_item"}))
			create(t, user, "dto", map[string]string{"name": "user_short", "factory_body": factoryBody("UserShort")})
			require.NoError(t, service.Flush())
			assert.Equal(t, strings.Replace(manual, "func NewUserView("+params+") *UserView {", "func NewUserItem("+params+") *UserItem {", 1)+
				"\nfunc NewUserShort() *UserShort {\n\treturn &UserShort{}\n}\n", read(t, path))
		})
	}
}

// Endpoint с ручным net/http: после смены Response импорт http остаётся один.
func TestTemplateHandwrittenNetHttp(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir := t.TempDir()
			root := readTemplate(t, l.template, dir)
			ctl := create(t, newShopNode(t, root, l.module), "controller", map[string]string{"name": "user", "path": "/api/user", "has_endpoints": "1"})
			create(t, ctl, "endpoint", map[string]string{
				"name": "get", "method": "Get", "path": "",
				"request": "request.UserGet", "response": "response.UserView", "body": "\treturn nil, nil",
			})
			require.NoError(t, root.Flush())

			path := filepath.Join(dir, l.goRoot, "api/controller/user/get.go")
			manual := strings.Replace(read(t, path), "\t\"context\"\n", "\t\"context\"\n\t\"net/http\"\n", 1)
			manual = strings.Replace(manual, "\treturn nil, nil", "\treturn nil, echo.NewHTTPError(http.StatusNotFound)", 1)
			manual = strings.Replace(manual, "\t\"github.com/vologzhan/shop/api/request", "\t\"github.com/labstack/echo/v4\"\n\t\"github.com/vologzhan/shop/api/request", 1)
			require.NoError(t, os.WriteFile(path, []byte(manual), 0o644))

			service := reread(t, l, dir)
			get := child(t, child(t, service, "controller", "user"), "endpoint", "Get")
			require.NoError(t, get.SetValues(map[string]string{"response": "response.UserList"}))
			require.NoError(t, service.Flush())

			got := read(t, path)
			assert.Equal(t, strings.Replace(manual, "response.UserView", "response.UserList", 1), got)
			assert.Equal(t, 1, strings.Count(got, "/http\""))
		})
	}
}

// Dto с именем time объявляет тип Time, тип времени остаётся types.Time (Р5).
func TestTemplateDtoNamedTime(t *testing.T) {
	dir := t.TempDir()
	root := readTemplate(t, "maker", dir)
	item := create(t, newShopNode(t, root, "github.com/vologzhan/shop"), "response", map[string]string{"name": "item"})
	dto := create(t, item, "dto", map[string]string{"name": "time", "factory_body": factoryBody("Time")})
	create(t, dto, "field", map[string]string{"name": "at", "type_go": "time.Time", "type_ts": "types.Time", "tags": `json:"at"`})
	create(t, dto, "field", map[string]string{"name": "next", "type_go": "Time", "type_ts": "response.Time", "optional": "1", "tags": `json:"next"`})
	require.NoError(t, root.Flush())

	assertFiles(t, filepath.Join(dir, "shop"), map[string]string{
		"frontend/src/api/response/item.ts": lines(
			"import type * as types from '../types'",
			"import type * as response from '.'", "",
			"export type Time = {", "  at: types.Time", "  next: response.Time | null", "}", ""),
		"backend/api/response/item.go": lines(
			"package response", "", `import "time"`, "",
			"type Time struct {",
			"\tAt   time.Time `json:\"at\"`",
			"\tNext *Time     `json:\"next\"`",
			"}"),
	})
}

// Сам maker-gui написан в новом формате: читается шаблоном maker целиком, у каждого Dto есть
// фабрика, типы endpoint — Dto своего раздела.
func TestTemplateReadsSelf(t *testing.T) {
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	self := child(t, readTemplate(t, "maker", filepath.Dir(root)), "service", filepath.Base(root))
	assert.Equal(t, "github.com/vologzhan/maker-gui", self.ValueString("module"))

	dtos := map[string]bool{}
	count := map[string]int{}
	for _, section := range []string{"request", "response"} {
		files, err := self.Children(section)
		require.NoError(t, err)
		for _, f := range files {
			if strings.HasSuffix(f.ValueString("name"), "_test") {
				continue
			}
			list, err := f.Children("dto")
			require.NoError(t, err)
			for _, d := range list {
				name := d.ValueString("name")
				dtos[section+"."+name] = true
				count[section]++
				assert.NotEmpty(t, d.ValueString("factory_body"), "%s.%s", section, name)
				fields, err := d.Children("field")
				require.NoError(t, err)
				assert.NotEmpty(t, fields, "%s.%s", section, name)
			}
		}
	}

	ctls, err := self.Children("controller")
	require.NoError(t, err)
	count["controller"] = len(ctls)
	for _, c := range ctls {
		eps, err := c.Children("endpoint")
		require.NoError(t, err)
		count["endpoint"] += len(eps)
		for _, e := range eps {
			for _, typ := range []string{e.ValueString("request"), e.ValueString("response")} {
				assert.True(t, typ == "http.Empty" || dtos[typ], "%s.%s: %q", c.ValueString("name"), e.ValueString("name"), typ)
			}
		}
	}
	assert.Equal(t, map[string]int{"controller": 11, "endpoint": 39, "request": 39, "response": 49}, count)
}
