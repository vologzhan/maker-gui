package models_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

const emptyBody = "\treturn nil, nil"

func newController(t *testing.T, svc *models.Service, name string) *models.Controller {
	t.Helper()
	c, err := models.NewController(svc, uuid.New(), name, "")
	require.NoError(t, err)
	return c
}

func newEndpoint(t *testing.T, c *models.Controller, v models.EndpointValues) *models.Endpoint {
	t.Helper()
	e, err := models.NewEndpoint(c, uuid.New(), v)
	require.NoError(t, err)
	return e
}

func endpointNamed(t *testing.T, svc *models.Service, name string) *models.Endpoint {
	t.Helper()
	ctls, err := svc.Controllers()
	require.NoError(t, err)
	for _, c := range ctls {
		eps, err := c.Endpoints()
		require.NoError(t, err)
		for _, e := range eps {
			if v, _ := e.Values(); v.Name == name {
				return e
			}
		}
	}
	t.Fatalf("endpoint %q not found", name)
	return nil
}

func endpointValues(t *testing.T, e *models.Endpoint) models.EndpointValues {
	t.Helper()
	v, err := e.Values()
	require.NoError(t, err)
	return v
}

// handler — файл endpoint Create с типами запроса и ответа и телом Handle.
func handler(request, response, body string) string {
	imports := []string{}
	if strings.HasPrefix(request, "request.") {
		imports = append(imports, "\t\"github.com/vologzhan/shop/api/request\"")
	}
	if strings.HasPrefix(response, "response.") {
		imports = append(imports, "\t\"github.com/vologzhan/shop/api/response\"")
	}
	if request == "http.Empty" || response == "http.Empty" {
		imports = append(imports, "\t\"github.com/vologzhan/shop/util/http\"")
	}
	return lines("package user", "", "import (", "\t\"context\"", "", strings.Join(imports, "\n"), ")", "",
		"type Create struct {", "\t// todo di", "}", "",
		"func (c *Create) Handle(ctx context.Context, req "+request+") (*"+response+", error) {", body, "}")
}

// Контроллер создаёт файлы своего имени в обоих разделах; существующий файл остаётся (№28, №38).
func TestControllerCreatesDtoFiles(t *testing.T) {
	dir, svc := newService(t, "go")
	newDto(t, newFile(t, svc, models.SectionRequest, "user_profile"), "filter")
	newController(t, svc, "user_profile")
	require.NoError(t, svc.Flush())

	svc = readShop(t, "go", dir)
	newController(t, svc, "item")
	require.NoError(t, svc.Flush())
	for _, section := range []models.Section{models.SectionRequest, models.SectionResponse} {
		assert.ElementsMatch(t, []string{"user_profile", "item"}, fileNames(t, svc, section))
		assert.FileExists(t, filepath.Join(dir, "shop/api", string(section), "item_factory.go"))
	}
	assert.Equal(t, []string{"filter"}, dtoNames(t, dtoNamed(t, svc, models.SectionRequest, "filter").File()))
	ctls, err := svc.Controllers()
	require.NoError(t, err)
	assert.Len(t, ctls, 2, "прочитанный контроллер остаётся в списке")

	newController(t, svc, "item2")
	newController(t, svc, "item_2")
	assert.Len(t, fileNames(t, svc, models.SectionRequest), 3, "файл item2 уже есть")

	// имя, с которым файлов не будет, — ошибка, и ничего не создано
	for _, name := range []string{"index", "request", "response", "call"} {
		_, err = models.NewController(svc, uuid.New(), name, "")
		assertFieldErr(t, err, "name")
		assertFieldErr(t, ctls[0].Update(name, ""), "name")
	}
	ctls, err = svc.Controllers()
	require.NoError(t, err)
	assert.Len(t, ctls, 4)
	assert.Len(t, fileNames(t, svc, models.SectionRequest), 3)
}

// Смена Request и Response туда и обратно: типы Go и TS, заготовка тела и импорты следуют за выбором.
func TestEndpointDtos(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir, svc := newService(t, l.template)
			file := func(name string) string { return read(t, filepath.Join(dir, l.goRoot, "api/controller/user", name)) }
			ts := func() string { return read(t, filepath.Join(dir, "shop/frontend/src/api/controller/user.ts")) }
			ctl := newController(t, svc, "user")
			in := newDto(t, newFile(t, svc, models.SectionRequest, "common"), "user_create")
			out := newDto(t, newFile(t, svc, models.SectionResponse, "common"), "user_create")
			want := models.EndpointValues{Name: "create", Method: "POST", Path: "/:id", Request: in.Id()}
			newEndpoint(t, ctl, want)
			require.NoError(t, svc.Flush())
			created := file("create.go")
			assert.Equal(t, handler("request.UserCreate", "http.Empty", emptyBody), created)
			if l.template == "maker" {
				assert.Contains(t, ts(), "  create: (req: request.UserCreate) => call<void>('Post', '/api/user' + '/:id', req, request.UserCreate),\n")
			}

			svc = readShop(t, l.template, dir)
			e := endpointNamed(t, svc, "create")
			in, out = dtoNamed(t, svc, models.SectionRequest, "user_create"), dtoNamed(t, svc, models.SectionResponse, "user_create")
			want.Request = in.Id()
			assert.Equal(t, want, endpointValues(t, e))
			assert.False(t, e.HandlerChanged())

			v := want
			v.Request, v.Response = uuid.Nil, out.Id()
			require.NoError(t, e.Update(v))
			assert.Equal(t, v, endpointValues(t, e))
			require.NoError(t, svc.Flush())
			assert.Equal(t, handler("http.Empty", "response.UserCreate", todoBody), file("create.go"))
			if l.template == "maker" {
				assert.Contains(t, ts(), "  create: () => call<response.UserCreate>('Post', '/api/user' + '/:id'),\n")
			}

			require.NoError(t, e.Update(want))
			require.NoError(t, svc.Flush())
			assert.Equal(t, created, file("create.go"))
		})
	}
}

// Тело, написанное человеком, смену Response не замечает (№45).
func TestEndpointKeepsHandwrittenBody(t *testing.T) {
	dir, svc := newService(t, "go")
	ctl := newController(t, svc, "user")
	out := newDto(t, newFile(t, svc, models.SectionResponse, "common"), "user_view")
	newEndpoint(t, ctl, models.EndpointValues{Name: "create", Method: "POST", Response: out.Id()})
	require.NoError(t, svc.Flush())
	path := filepath.Join(dir, "shop/api/controller/user/create.go")
	manual := "\tv := response.NewUserView()\n\treturn v, nil"
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(read(t, path), todoBody, manual, 1)), 0o644))

	svc = readShop(t, "go", dir)
	e := endpointNamed(t, svc, "create")
	assert.True(t, e.HandlerChanged())
	require.NoError(t, e.Update(models.EndpointValues{Name: "create", Method: "POST"}))
	require.NoError(t, svc.Flush())
	got := read(t, path)
	assert.Contains(t, got, "(*http.Empty, error) {\n"+manual+"\n}")
	assert.True(t, e.HandlerChanged())
}

// Ручной net/http занимает имя http: сделать раздел пустым нельзя, файл прежний; после удаления Dto
// раздел пуст всё равно (Р10, №20).
func TestEndpointHttpNameTaken(t *testing.T) {
	dir, svc := newService(t, "go")
	ctl := newController(t, svc, "user")
	in := newDto(t, newFile(t, svc, models.SectionRequest, "common"), "filter")
	common := newFile(t, svc, models.SectionResponse, "common")
	out := newDto(t, common, "user_view")
	newDto(t, common, "user_list")
	newEndpoint(t, ctl, models.EndpointValues{Name: "create", Method: "POST", Request: in.Id(), Response: out.Id()})
	require.NoError(t, svc.Flush())
	path := filepath.Join(dir, "shop/api/controller/user/create.go")
	clean := read(t, path)
	withHttp := func(imp, name string) string {
		s := strings.Replace(clean, "\t\"context\"\n", "\t\"context\"\n\t"+imp+"\n", 1)
		return strings.Replace(s, todoBody, "\tpanic("+name+".StatusOK)", 1)
	}
	manual := withHttp("\"net/http\"", "http")
	require.NoError(t, os.WriteFile(path, []byte(manual), 0o644))

	svc = readShop(t, "go", dir)
	e := endpointNamed(t, svc, "create")
	taken, err := e.HttpNameTaken()
	require.NoError(t, err)
	assert.True(t, taken)
	v := endpointValues(t, e)
	for field, change := range map[string]func(*models.EndpointValues){
		"request_id":  func(v *models.EndpointValues) { v.Request = uuid.Nil },
		"response_id": func(v *models.EndpointValues) { v.Response = uuid.Nil },
	} {
		bad := v
		change(&bad)
		assertFieldErr(t, e.Update(bad), field)
	}
	assert.Equal(t, v, endpointValues(t, e))
	require.NoError(t, svc.Flush())
	assert.Equal(t, manual, read(t, path))

	// другой Dto имени http не требует
	v.Response = dtoNamed(t, svc, models.SectionResponse, "user_list").Id()
	require.NoError(t, e.Update(v))
	require.NoError(t, e.DropDto(models.SectionResponse))
	v.Response = uuid.Nil
	assert.Equal(t, v, endpointValues(t, e))
	v.Path = "/all"
	require.NoError(t, e.Update(v), "раздел уже пуст — остальное можно менять")
	require.NoError(t, svc.Flush())
	want := strings.Replace(manual, "\t\"github.com/vologzhan/shop/api/response\"\n", "", 1)
	assert.Equal(t, strings.Replace(want, "response.UserView", "http.Empty", 1), read(t, path))

	// псевдоним освобождает имя
	require.NoError(t, os.WriteFile(path, []byte(withHttp("nethttp \"net/http\"", "nethttp")), 0o644))
	svc = readShop(t, "go", dir)
	e = endpointNamed(t, svc, "create")
	taken, err = e.HttpNameTaken()
	require.NoError(t, err)
	assert.False(t, taken)
	require.NoError(t, e.Update(models.EndpointValues{Name: "create", Method: "POST"}))
	require.NoError(t, svc.Flush())
	got := read(t, path)
	assert.Contains(t, got, "\tnethttp \"net/http\"\n")
	assert.Contains(t, got, "\t\"github.com/vologzhan/shop/util/http\"\n")
}

// Переименование Dto меняет тип у endpoint любого контроллера, только своего раздела.
func TestDtoRenameUpdatesEndpoints(t *testing.T) {
	dir, svc := newService(t, "maker")
	in := newDto(t, newFile(t, svc, models.SectionRequest, "common"), "filter")
	out := newDto(t, newFile(t, svc, models.SectionResponse, "common"), "filter")
	newEndpoint(t, newController(t, svc, "item"), models.EndpointValues{Name: "list", Method: "GET", Request: in.Id()})
	newEndpoint(t, newController(t, svc, "user"), models.EndpointValues{Name: "create", Method: "POST", Request: in.Id(), Response: out.Id()})
	require.NoError(t, svc.Flush())

	svc = readShop(t, "maker", dir)
	ctls, err := svc.Controllers()
	require.NoError(t, err)
	newEndpoint(t, ctls[0], models.EndpointValues{Name: "extra", Method: "GET"})
	eps, err := ctls[0].Endpoints()
	require.NoError(t, err)
	assert.Len(t, eps, 2, "прочитанный endpoint остаётся в списке")
	in = dtoNamed(t, svc, models.SectionRequest, "filter")
	used, err := svc.DtoEndpoints(dtoNamed(t, svc, models.SectionResponse, "filter"))
	require.NoError(t, err)
	assert.Equal(t, []*models.Endpoint{endpointNamed(t, svc, "create")}, used)
	require.NoError(t, in.Rename("search"))
	require.NoError(t, svc.Flush())

	assert.Equal(t, in.Id(), endpointValues(t, endpointNamed(t, svc, "list")).Request)
	assert.Equal(t, handler("request.Search", "response.Filter", todoBody), read(t, filepath.Join(dir, "shop/backend/api/controller/user/create.go")))
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/api/controller/item/list.go")), "req request.Search) (*http.Empty, error)")
	assert.Contains(t, read(t, filepath.Join(dir, "shop/frontend/src/api/controller/item.ts")), "(req: request.Search) => call<void>('Get', '/api/item' + '', req, request.Search),")
}

// Неизвестный тип в коде и Dto не из раздела — ошибки своих полей.
func TestEndpointUnknownDto(t *testing.T) {
	dir, svc := newService(t, "go")
	ctl := newController(t, svc, "user")
	in := newDto(t, newFile(t, svc, models.SectionRequest, "common"), "filter")
	_, err := models.NewEndpoint(ctl, uuid.New(), models.EndpointValues{Name: "x", Method: "GET", Response: in.Id()})
	assertFieldErr(t, err, "response_id")
	eps, err := ctl.Endpoints()
	require.NoError(t, err)
	assert.Empty(t, eps)
	newEndpoint(t, ctl, models.EndpointValues{Name: "create", Method: "POST", Request: in.Id()})
	require.NoError(t, svc.Flush())
	path := filepath.Join(dir, "shop/api/controller/user/create.go")
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(read(t, path), "*http.Empty", "*response.Gone", 1)), 0o644))

	svc = readShop(t, "go", dir)
	v, err := endpointNamed(t, svc, "create").Values()
	assert.Equal(t, models.FieldErrors{models.FieldError{Name: "response_id", Message: "unknown type 'response.Gone'"}}, err)
	assert.Equal(t, "create", v.Name)
	assert.Equal(t, dtoNamed(t, svc, models.SectionRequest, "filter").Id(), v.Request)
}

// Контроллер с запрещённым именем, прочитанный с диска, правится, пока имя прежнее.
func TestReservedControllerKeepsName(t *testing.T) {
	dir, svc := newService(t, "go")
	newController(t, svc, "item")
	require.NoError(t, svc.Flush())
	api := filepath.Join(dir, "shop/api/controller")
	require.NoError(t, os.Rename(filepath.Join(api, "item"), filepath.Join(api, "call")))
	for _, path := range []string{"di.go", "call/di.go"} {
		path = filepath.Join(api, path)
		require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(read(t, path), "item", "call")), 0o644))
	}

	svc = readShop(t, "go", dir)
	ctls, err := svc.Controllers()
	require.NoError(t, err)
	require.Len(t, ctls, 1)
	require.NoError(t, ctls[0].Update("call", "/api/other"))
	assert.Equal(t, "/api/other", ctls[0].Path())
}
