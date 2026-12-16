package models_test

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

const userUrl = "http://localhost:8081"

func buildService(t *testing.T, dir string) {
	t.Helper()
	if testing.Short() {
		t.Skip("собирает сгенерированный сервис")
	}
	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = filepath.Join(dir, "shop")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go vet:\n%s", out)
}

func newClient(t *testing.T, svc *models.Service, v models.ClientValues) *models.Client {
	t.Helper()
	if v.TimeoutMs == 0 {
		v.TimeoutMs = models.DefaultTimeoutMs
	}
	c, err := models.NewClient(svc, uuid.New(), v)
	require.NoError(t, err)
	return c
}

func clientNamed(t *testing.T, svc *models.Service, name string) *models.Client {
	t.Helper()
	clients, err := svc.Clients()
	require.NoError(t, err)
	for _, c := range clients {
		if c.Name() == name {
			return c
		}
	}
	t.Fatalf("client %q not found", name)
	return nil
}

func clientValues(t *testing.T, c *models.Client) models.ClientValues {
	t.Helper()
	v, err := c.Values()
	require.NoError(t, err)
	return v
}

func clientFile(t *testing.T, c *models.Client, section models.Section) *models.DtoFile {
	t.Helper()
	files, err := c.DtoFiles(section)
	require.NoError(t, err)
	require.Len(t, files, 1)
	return files[0]
}

func newMethod(t *testing.T, c *models.Client, source string, v models.EndpointValues) *models.Endpoint {
	t.Helper()
	e, err := models.NewClientEndpoint(c, uuid.New(), v)
	require.NoError(t, err)
	require.NoError(t, e.SetSource(source))
	return e
}

// userClient — клиент user-service: GET с заголовком, полем path и вложенным Dto в ответе и POST без
// Dto с собственными настройками.
func userClient(t *testing.T, svc *models.Service) *models.Client {
	t.Helper()
	c := newClient(t, svc, models.ClientValues{Name: "user-service", Source: "user-service", ClientSettings: models.ClientSettings{Url: userUrl}})

	get := newDto(t, clientFile(t, c, models.SectionRequest), "user_get")
	require.NoError(t, get.SetSource("user_get"))
	newField(t, get, models.FieldValues{Name: "id", Type: scalar("int"), Sources: []string{typeconv.SourcePath}})
	account := newField(t, get, models.FieldValues{Name: "account", Type: scalar("string"), Sources: []string{typeconv.SourceHeader}, Header: "X-Account"})
	require.NoError(t, account.SetSource("account_id"))

	profile := newDto(t, clientFile(t, c, models.SectionResponse), "profile")
	require.NoError(t, profile.SetSource("user_profile"))
	newField(t, profile, models.FieldValues{Name: "born_at", Type: scalar("datetime")})
	user := newDto(t, clientFile(t, c, models.SectionResponse), "user")
	require.NoError(t, user.SetSource("user"))
	name := newField(t, user, models.FieldValues{Name: "name", Type: scalar("string")})
	require.NoError(t, name.SetSource("full_name"))
	newField(t, user, models.FieldValues{Name: "profile", Type: object(profile)})

	newMethod(t, c, "user/get", models.EndpointValues{Name: "user_get", Method: "GET", Path: "/user/:id", Request: get.Id(), Response: user.Id()})
	timeout, retries := 30000, 0
	newMethod(t, c, "user/touch", models.EndpointValues{Name: "user_touch", Method: "POST", Path: "/user/touch", TimeoutMs: &timeout, Retries: &retries})

	return c
}

// Новый сервис без клиентов собирается; с клиентом, созданным моделью, — тоже, а после
// перечитывания значения, ссылки на источник и настройки те же (SCHEMA.md).
func TestClientWriteAndRead(t *testing.T) {
	dir, svc := newService(t, "go")
	_, err := models.NewController(svc, uuid.New(), "order", "")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	assert.True(t, svc.HasClients())
	buildService(t, dir)

	userClient(t, svc)
	newClient(t, svc, models.ClientValues{Name: "breed-service", ClientSettings: models.ClientSettings{Url: "https://breed.io/v1", TimeoutMs: 500, Retries: 3}})
	require.NoError(t, svc.Flush())
	buildService(t, dir)

	client := filepath.Join(dir, "shop/client")
	assert.Equal(t, lines("package client", "",
		"import (", "\tbreed_service \"github.com/vologzhan/shop/client/breed-service\"",
		"\tuser_service \"github.com/vologzhan/shop/client/user-service\"", ")", "",
		"type Config struct {", "\tUserService  string", "\tBreedService string", "}", "",
		"type Clients struct {", "\tUserService  *user_service.Client", "\tBreedService *breed_service.Client", "}", "",
		"func New(c Config) *Clients {", "\treturn &Clients{", "\t\t// maker:keep-di-clients",
		"\t\tUserService:  user_service.New(c.UserService),", "\t\tBreedService: breed_service.New(c.BreedService),", "\t}", "}",
	), read(t, filepath.Join(client, "di.go")))
	assert.Contains(t, read(t, filepath.Join(client, "user-service/di.go")), "\n// maker:source=user-service\ntype Client struct {")
	assert.Contains(t, read(t, filepath.Join(client, "breed-service/di.go")), ")\n\ntype Client struct {\n\thttp *http.Client\n}\n\nfunc New(url string) *Client {\n"+
		"\treturn &Client{http.NewClient(url, http.Timeout(500*time.Millisecond), http.Retries(3))}\n}\n")
	assert.Equal(t, lines("package user_service", "",
		"import (", "\t\"context\"", "\t\"time\"", "", "\t\"github.com/vologzhan/shop/util/http\"", ")", "",
		"// maker:endpoint=user/get",
		"func (c *Client) UserGet(ctx context.Context, req UserGetRequest) (*UserResponse, error) {",
		"\treturn http.Call[UserResponse](ctx, c.http, http.MethodGet, \"/user/:id\", req)", "}", "",
		"// maker:endpoint=user/touch",
		"func (c *Client) UserTouch(ctx context.Context, req http.Empty) (*http.Empty, error) {",
		"\treturn http.Call[http.Empty](ctx, c.http, http.MethodPost, \"/user/touch\", req, http.Timeout(30000*time.Millisecond), http.Retries(0))", "}",
	), read(t, filepath.Join(client, "user-service/client.go")))
	assert.Equal(t, lines("package user_service", "",
		"// maker:dto=UserGet", "type UserGetRequest struct {",
		"\tId      int    `path:\"id\" json:\"-\"`", "\tAccount string `header:\"X-Account\" json:\"-\"` // maker:field=account_id", "}",
	), read(t, filepath.Join(client, "user-service/request.go")))
	assert.Equal(t, lines("package user_service", "", "import \"time\"", "",
		"// maker:dto=UserProfile", "type ProfileResponse struct {", "\tBornAt time.Time `json:\"born_at\"`", "}", "",
		"// maker:dto=User", "type UserResponse struct {",
		"\tName    string          `json:\"full_name\"` // maker:field=full_name", "\tProfile ProfileResponse `json:\"profile\"`", "}",
	), read(t, filepath.Join(client, "user-service/response.go")))
	assert.Contains(t, read(t, filepath.Join(dir, "shop/util/env/viper.go")), "\t\tUserService:  viper.GetString(\"USER_SERVICE_URL\"),\n\t\tBreedService: viper.GetString(\"BREED_SERVICE_URL\"),\n")
	for _, name := range []string{".env", ".env.example"} {
		assert.True(t, strings.HasSuffix(read(t, filepath.Join(dir, "shop", name)), "\nUSER_SERVICE_URL="+userUrl+"\nBREED_SERVICE_URL=https://breed.io/v1\n"), name)
	}

	svc = readShop(t, "go", dir)
	assert.True(t, svc.HasClients())
	breed := clientNamed(t, svc, "breed-service")
	assert.Equal(t, models.ClientValues{Name: "breed-service", ClientSettings: models.ClientSettings{EnvKey: "BREED_SERVICE", Url: "https://breed.io/v1", TimeoutMs: 500, Retries: 3}}, clientValues(t, breed))
	assert.Empty(t, must(breed.Endpoints())(t))
	assertUserClient(t, clientNamed(t, svc, "user-service"))
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		require.NoError(t, err)
		return v
	}
}

// assertUserClient — прочитанный клиент userClient.
func assertUserClient(t *testing.T, c *models.Client) {
	t.Helper()
	assert.Equal(t, models.ClientValues{Name: "user-service", Source: "user-service", ClientSettings: models.ClientSettings{EnvKey: "USER_SERVICE", Url: userUrl, TimeoutMs: models.DefaultTimeoutMs}}, clientValues(t, c))

	requests, responses := must(c.Dtos(models.SectionRequest))(t), must(c.Dtos(models.SectionResponse))(t)
	require.Len(t, requests, 1)
	require.Len(t, responses, 2)
	get, profile, user := requests[0], responses[0], responses[1]
	for dto, want := range map[*models.Dto][2]string{get: {"user_get", "user_get"}, profile: {"profile", "user_profile"}, user: {"user", "user"}} {
		assert.Equal(t, want, [2]string{dto.Name(), dto.Source()})
	}
	assert.Equal(t, []models.FieldValues{
		{Section: models.SectionRequest, Name: "id", Type: scalar("int"), Sources: []string{"path"}},
		{Section: models.SectionRequest, Name: "account", Type: scalar("string"), Sources: []string{"header"}, Header: "X-Account"},
	}, fieldsOf(t, get))
	assert.Equal(t, []models.FieldValues{
		{Section: models.SectionResponse, Name: "name", Type: scalar("string")},
		{Section: models.SectionResponse, Name: "profile", Type: object(profile)},
	}, fieldsOf(t, user))
	assert.Equal(t, "account_id", must(get.Fields())(t)[1].Source())
	assert.Equal(t, "full_name", must(user.Fields())(t)[0].Source())
	assert.Equal(t, "profile", must(user.Fields())(t)[1].Source())

	methods := must(c.Endpoints())(t)
	require.Len(t, methods, 2)
	timeout, retries := 30000, 0
	assert.Equal(t, models.EndpointValues{Name: "user_get", Method: "GET", Path: "/user/:id", Request: get.Id(), Response: user.Id()}, endpointValues(t, methods[0]))
	assert.Equal(t, models.EndpointValues{Name: "user_touch", Method: "POST", Path: "/user/touch", TimeoutMs: &timeout, Retries: &retries}, endpointValues(t, methods[1]))
	assert.Equal(t, "user/get", methods[0].Source())
	assert.Equal(t, "/user/:id", methods[0].FullPath())
	assert.Same(t, c, methods[0].Client())
}

// Правка прочитанного клиента: настройки метода ставятся и снимаются, переименование Dto и поля
// доходит до ссылок, имя в источнике остаётся; метод и Dto удаляются.
func TestClientEdit(t *testing.T) {
	dir, svc := newService(t, "go")
	userClient(t, svc)
	require.NoError(t, svc.Flush())

	svc = readShop(t, "go", dir)
	c := clientNamed(t, svc, "user-service")
	methods := must(c.Endpoints())(t)
	get, touch := methods[0], methods[1]
	timeout := 100
	v := endpointValues(t, get)
	v.Name, v.TimeoutMs = "find", &timeout
	require.NoError(t, get.Update(v))
	v = endpointValues(t, touch)
	v.TimeoutMs, v.Retries = nil, nil
	require.NoError(t, touch.Update(v))

	responses := must(c.Dtos(models.SectionResponse))(t)
	require.NoError(t, responses[0].Rename("bio"))
	require.NoError(t, responses[1].Rename("person"))
	name := must(responses[1].Fields())(t)[0]
	require.NoError(t, name.Update(models.FieldValues{Name: "title", Type: array(scalar("string"))}))
	require.NoError(t, svc.Flush())
	buildService(t, dir)

	src := read(t, filepath.Join(dir, "shop/client/user-service/client.go"))
	assert.Contains(t, src, "// maker:endpoint=user/get\nfunc (c *Client) Find(ctx context.Context, req UserGetRequest) (*PersonResponse, error) {\n"+
		"\treturn http.Call[PersonResponse](ctx, c.http, http.MethodGet, \"/user/:id\", req, http.Timeout(100*time.Millisecond))\n")
	assert.Contains(t, src, "http.MethodPost, \"/user/touch\", req)\n")
	assert.Contains(t, read(t, filepath.Join(dir, "shop/client/user-service/response.go")),
		"// maker:dto=User\ntype PersonResponse struct {\n\tTitle   []string    `json:\"full_name\"` // maker:field=full_name\n\tProfile BioResponse `json:\"profile\"`\n}")

	require.NoError(t, name.Update(models.FieldValues{Name: "full_name", Type: scalar("string")}))
	require.NoError(t, touch.Delete())
	require.NoError(t, get.DropDto(models.SectionRequest))
	require.NoError(t, must(c.Dtos(models.SectionRequest))(t)[0].Delete())
	require.NoError(t, svc.Flush())
	buildService(t, dir)
	assert.Contains(t, read(t, filepath.Join(dir, "shop/client/user-service/response.go")), "\tFullName string      `json:\"full_name\"`\n")
	assert.Equal(t, "package user_service\n", read(t, filepath.Join(dir, "shop/client/user-service/request.go")))

	c = clientNamed(t, readShop(t, "go", dir), "user-service")
	methods = must(c.Endpoints())(t)
	require.Len(t, methods, 1)
	assert.Equal(t, "find", endpointValues(t, methods[0]).Name)
}

// Файлы клиента переименовать и удалить нельзя, имена Dto клиента не пересекаются с Dto сервиса.
func TestClientDtoFiles(t *testing.T) {
	_, svc := newService(t, "go")
	newDto(t, newFile(t, svc, models.SectionResponse, "user"), "user")
	c := userClient(t, svc)
	file := clientFile(t, c, models.SectionResponse)

	assertStatus(t, file.Rename("other"), 400)
	assertStatus(t, file.Delete(), 400)
	_, err := models.NewDto(file, uuid.New(), "user")
	assertFieldErr(t, err, "name")
	assert.Len(t, must(svc.Dtos(models.SectionResponse))(t), 1)
}

// Удаление клиента возвращает файлы сервиса к исходным.
func TestClientDelete(t *testing.T) {
	dir, svc := newService(t, "go")
	require.NoError(t, svc.Flush())
	before := snapshot(t, dir)

	svc = readShop(t, "go", dir)
	userClient(t, svc)
	require.NoError(t, svc.Flush())
	require.NotEqual(t, before, snapshot(t, dir))

	svc = readShop(t, "go", dir)
	require.NoError(t, clientNamed(t, svc, "user-service").Delete())
	require.NoError(t, svc.Flush())
	assert.Equal(t, before, snapshot(t, dir))
	assert.Empty(t, must(svc.Clients())(t))
	assert.NoDirExists(t, filepath.Join(dir, "shop/client/user-service"))
}

// Клиента с неверными значениями, занятым именем или ключом .env нет ни в памяти, ни на диске.
func TestClientErrors(t *testing.T) {
	dir, svc := newService(t, "go")
	first := newClient(t, svc, models.ClientValues{Name: "user-service", ClientSettings: models.ClientSettings{EnvKey: "USERS", Url: userUrl}})
	require.NoError(t, svc.Flush())
	before := snapshot(t, dir)

	valid := models.ClientSettings{Url: userUrl, TimeoutMs: 1}
	for field, v := range map[string]models.ClientValues{
		"name":       {Name: "user-service", ClientSettings: valid},
		"url":        {Name: "a", ClientSettings: models.ClientSettings{TimeoutMs: 1}},
		"env_key":    {Name: "a", ClientSettings: models.ClientSettings{EnvKey: "USERS", Url: userUrl, TimeoutMs: 1}},
		"timeout_ms": {Name: "a", ClientSettings: models.ClientSettings{Url: userUrl}},
		"retries":    {Name: "a", ClientSettings: models.ClientSettings{Url: userUrl, TimeoutMs: 1, Retries: -1}},
	} {
		_, err := models.NewClient(svc, uuid.New(), v)
		assertFieldErr(t, err, field)
	}
	for _, name := range []string{"", "User"} {
		_, err := models.NewClient(svc, uuid.New(), models.ClientValues{Name: name, ClientSettings: valid})
		assertFieldErr(t, err, "name")
	}
	assertFieldErr(t, first.Update(models.ClientSettings{Url: userUrl}), "timeout_ms")
	// ключ выведен из имени и занят: ошибка у имени
	newClient(t, svc, models.ClientValues{Name: "b", ClientSettings: models.ClientSettings{EnvKey: "A", Url: userUrl}})
	_, err := models.NewClient(svc, uuid.New(), models.ClientValues{Name: "a", ClientSettings: valid})
	assertFieldErr(t, err, "name")

	assert.Len(t, must(svc.Clients())(t), 2)
	require.NoError(t, clientNamed(t, svc, "b").Delete())
	require.NoError(t, svc.Flush())
	assert.Equal(t, before, snapshot(t, dir))
}

// Сервис, созданный до раздела Clients (копия в testdata): клиентов нет и создать нельзя, новый
// контроллер встаёт без clients, main.go прежний, сервис собирается (№18).
func TestServiceBeforeClients(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS("testdata/before-clients")))
	main := read(t, filepath.Join(dir, "shop/main.go"))

	svc := readShop(t, "go", dir)
	assert.False(t, svc.HasClients())
	assert.Empty(t, must(svc.Clients())(t))
	_, err := models.NewClient(svc, uuid.New(), models.ClientValues{Name: "user-service", ClientSettings: models.ClientSettings{Url: userUrl, TimeoutMs: 1}})
	assertStatus(t, err, 400)

	_, err = models.NewController(svc, uuid.New(), "order", "")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	buildService(t, dir)

	assert.Equal(t, main, read(t, filepath.Join(dir, "shop/main.go")))
	di := read(t, filepath.Join(dir, "shop/api/controller/di.go"))
	assert.Contains(t, di, "func New(server *echo.Echo, rep *repository.Repositories) {\n\tproduct.New(server, rep)\n\torder.New(server, rep)\n}")
	assert.NotContains(t, read(t, filepath.Join(dir, "shop/api/controller/order/di.go")), "client")
	assert.NoDirExists(t, filepath.Join(dir, "shop/client"))
}

// envCase — файлы сервиса с клиентом user-service: "" — файла нет; url — адрес, который читается.
type envCase struct {
	env, example string
	url          string
	// сразу после создания, после смены адреса, после смены ключа с прежним адресом
	created, moved, renamed [2]string
}

// Адрес клиента и файлы .env (№9): что есть на диске, то и дописывается; .env не создаётся.
func TestClientEnvFiles(t *testing.T) {
	const a, b, moved = "USER_SERVICE_URL=http://a\n", "USER_SERVICE_URL=http://b\n", "USER_SERVICE_URL=http://new\n"
	const foreign = "OTHER_URL=http://other\n"
	for name, c := range map[string]envCase{
		"no .env": {
			example: "HTTP_PORT=1\n" + b, url: "http://b",
			created: [2]string{"", "HTTP_PORT=1\n" + a},
			moved:   [2]string{"", "HTTP_PORT=1\n" + moved},
			renamed: [2]string{"", "HTTP_PORT=1\nUSERS_URL=http://b\n"},
		},
		"no line in .env": {
			env: "HTTP_PORT=1\n" + foreign, example: "HTTP_PORT=1\n" + b, url: "http://b",
			created: [2]string{"HTTP_PORT=1\n" + foreign + a, "HTTP_PORT=1\n" + a},
			moved:   [2]string{"HTTP_PORT=1\n" + foreign + moved, "HTTP_PORT=1\n" + moved},
			renamed: [2]string{"HTTP_PORT=1\n" + foreign + "USERS_URL=http://b\n", "HTTP_PORT=1\nUSERS_URL=http://b\n"},
		},
		"no line in .env.example": {
			env: "HTTP_PORT=1\n" + a, example: "HTTP_PORT=1\n", url: "http://a",
			created: [2]string{"HTTP_PORT=1\n" + a, "HTTP_PORT=1\n" + a},
			moved:   [2]string{"HTTP_PORT=1\n" + moved, "HTTP_PORT=1\n" + moved},
			renamed: [2]string{"HTTP_PORT=1\nUSERS_URL=http://a\n", "HTTP_PORT=1\nUSERS_URL=http://a\n"},
		},
		"different": {
			env: "HTTP_PORT=1\n" + a, example: "HTTP_PORT=1\n" + b, url: "http://a",
			created: [2]string{"HTTP_PORT=1\n" + a, "HTTP_PORT=1\n" + a},
			moved:   [2]string{"HTTP_PORT=1\n" + moved, "HTTP_PORT=1\n" + moved},
			renamed: [2]string{"HTTP_PORT=1\nUSERS_URL=http://a\n", "HTTP_PORT=1\nUSERS_URL=http://b\n"},
		},
		"empty value": {
			env: "HTTP_PORT=1\nUSER_SERVICE_URL=\n", example: "HTTP_PORT=1\n" + b, url: "http://b",
			created: [2]string{"HTTP_PORT=1\n" + a, "HTTP_PORT=1\n" + a},
			moved:   [2]string{"HTTP_PORT=1\n" + moved, "HTTP_PORT=1\n" + moved},
			renamed: [2]string{"HTTP_PORT=1\nUSERS_URL=\n", "HTTP_PORT=1\nUSERS_URL=http://b\n"},
		},
		"empty .env": {
			env: "\n", example: "HTTP_PORT=1\n" + b, url: "http://b",
			created: [2]string{a, "HTTP_PORT=1\n" + a},
			moved:   [2]string{moved, "HTTP_PORT=1\n" + moved},
			renamed: [2]string{"USERS_URL=http://b\n", "HTTP_PORT=1\nUSERS_URL=http://b\n"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Run("create", func(t *testing.T) {
				dir, svc := newService(t, "go")
				require.NoError(t, svc.Flush())
				strip := func(s string) string { return strings.NewReplacer(a, "", b, "", "USER_SERVICE_URL=\n", "").Replace(s) }
				writeEnv(t, dir, strip(c.env), strip(c.example), c)
				svc = readShop(t, "go", dir)
				newClient(t, svc, models.ClientValues{Name: "user-service", ClientSettings: models.ClientSettings{Url: "http://a"}})
				require.NoError(t, svc.Flush())
				assertEnv(t, dir, c.created)
				assert.Equal(t, "http://a", clientValues(t, clientNamed(t, readShop(t, "go", dir), "user-service")).Url)
			})
			for step, edit := range map[string]struct {
				change func(*models.ClientSettings)
				want   [2]string
			}{
				"new address": {func(s *models.ClientSettings) { s.Url = "http://new" }, c.moved},
				"new key":     {func(s *models.ClientSettings) { s.EnvKey = "USERS" }, c.renamed},
			} {
				t.Run(step, func(t *testing.T) {
					dir, svc := newService(t, "go")
					newClient(t, svc, models.ClientValues{Name: "user-service", ClientSettings: models.ClientSettings{Url: "http://a"}})
					require.NoError(t, svc.Flush())
					writeEnv(t, dir, c.env, c.example, c)

					svc = readShop(t, "go", dir)
					cl := clientNamed(t, svc, "user-service")
					settings := clientValues(t, cl).ClientSettings
					require.Equal(t, c.url, settings.Url)
					edit.change(&settings)
					require.NoError(t, cl.Update(settings))
					require.NoError(t, svc.Flush())
					assertEnv(t, dir, edit.want)

					read := clientValues(t, clientNamed(t, readShop(t, "go", dir), "user-service"))
					assert.Equal(t, settings, read.ClientSettings)
				})
			}
		})
	}
}

// writeEnv задаёт файлы .env сервиса; "" в случае c — файла нет.
func writeEnv(t *testing.T, dir, env, example string, c envCase) {
	t.Helper()
	for name, f := range map[string][2]string{".env": {c.env, env}, ".env.example": {c.example, example}} {
		path := filepath.Join(dir, "shop", name)
		if f[0] == "" {
			require.NoError(t, os.Remove(path))
			continue
		}
		require.NoError(t, os.WriteFile(path, []byte(strings.TrimPrefix(f[1], "\n")), 0o644))
	}
}

// assertEnv — содержимое .env и .env.example; "" — файла нет.
func assertEnv(t *testing.T, dir string, want [2]string) {
	t.Helper()
	got := [2]string{}
	for i, name := range []string{".env", ".env.example"} {
		b, err := os.ReadFile(filepath.Join(dir, "shop", name))
		if !os.IsNotExist(err) {
			require.NoError(t, err)
		}
		got[i] = string(b)
	}
	assert.Equal(t, want, got)
}

// Нет обоих файлов: клиент с адресом не создаётся и адрес не меняется, остальное — можно.
func TestClientNoEnvFiles(t *testing.T) {
	dir, svc := newService(t, "go")
	newClient(t, svc, models.ClientValues{Name: "user-service", ClientSettings: models.ClientSettings{Url: userUrl}})
	require.NoError(t, svc.Flush())
	require.NoError(t, os.Remove(filepath.Join(dir, "shop/.env")))
	require.NoError(t, os.Remove(filepath.Join(dir, "shop/.env.example")))
	before := snapshot(t, dir)

	svc = readShop(t, "go", dir)
	_, err := models.NewClient(svc, uuid.New(), models.ClientValues{Name: "other", ClientSettings: models.ClientSettings{Url: userUrl, TimeoutMs: 1}})
	assertFieldErr(t, err, "url")
	c := clientNamed(t, svc, "user-service")
	settings := clientValues(t, c).ClientSettings
	assert.Equal(t, models.ClientSettings{EnvKey: "USER_SERVICE", TimeoutMs: models.DefaultTimeoutMs}, settings)
	settings.Url = userUrl
	assertFieldErr(t, c.Update(settings), "url")
	require.NoError(t, svc.Flush())
	assert.Equal(t, before, snapshot(t, dir))

	settings.Url, settings.Retries = "", 2
	require.NoError(t, c.Update(settings))
	require.NoError(t, svc.Flush())
	after := snapshot(t, dir)
	maps.DeleteFunc(after, func(path, text string) bool { return before[path] == text })
	require.Len(t, after, 1)
	assert.Contains(t, after[filepath.Join(dir, "shop/client/user-service/di.go")], "http.Retries(2)")
}

// Новый ключ, строка с которым уже есть в .env, занимает её: второй такой же не появляется.
func TestClientTakesExistingEnvLine(t *testing.T) {
	dir, svc := newService(t, "go")
	newClient(t, svc, models.ClientValues{Name: "user-service", ClientSettings: models.ClientSettings{Url: "http://a"}})
	require.NoError(t, svc.Flush())
	for _, name := range []string{".env", ".env.example"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "shop", name), []byte("USERS_URL=http://old\nBREED_URL=http://old\nUSER_SERVICE_URL=http://a\n"), 0o644))
	}

	svc = readShop(t, "go", dir)
	c := clientNamed(t, svc, "user-service")
	settings := clientValues(t, c).ClientSettings
	settings.EnvKey = "USERS"
	require.NoError(t, c.Update(settings))
	newClient(t, svc, models.ClientValues{Name: "breed", ClientSettings: models.ClientSettings{Url: "http://b"}})
	require.NoError(t, svc.Flush())
	want := "USERS_URL=http://a\nBREED_URL=http://b\n"
	assertEnv(t, dir, [2]string{want, want})
}

// Закомментированная строка и ключ с другим началом — не адрес клиента; удаление клиента их не трогает,
// а ключ, вписанный руками и другому клиенту, остаётся.
func TestClientForeignEnvLines(t *testing.T) {
	dir, svc := newService(t, "go")
	for _, name := range []string{"users", "breed"} {
		newClient(t, svc, models.ClientValues{Name: name, ClientSettings: models.ClientSettings{Url: "http://a"}})
	}
	require.NoError(t, svc.Flush())
	const foreign = "HTTP_PORT=1\n# USERS_URL=http://old\n#USERS_URL=http://old\n  other-Service_URL = \"x y\"\nexport A_URL=1\nMY_USERS_URL=http://my # note\n"
	for _, name := range []string{".env", ".env.example"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "shop", name), []byte(foreign+"USERS_URL=http://a\n"), 0o644))
	}
	viper := filepath.Join(dir, "shop/util/env/viper.go")
	require.NoError(t, os.WriteFile(viper, []byte(strings.Replace(read(t, viper), "BREED_URL", "USERS_URL", 1)), 0o644))

	svc = readShop(t, "go", dir)
	assert.Equal(t, "http://a", clientValues(t, clientNamed(t, svc, "users")).Url)
	require.NoError(t, clientNamed(t, svc, "users").Delete())
	require.NoError(t, svc.Flush())
	assertEnv(t, dir, [2]string{foreign + "USERS_URL=http://a\n", foreign + "USERS_URL=http://a\n"})
	assert.Equal(t, "http://a", clientValues(t, clientNamed(t, svc, "breed")).Url)

	require.NoError(t, clientNamed(t, svc, "breed").Delete())
	require.NoError(t, svc.Flush())
	assertEnv(t, dir, [2]string{foreign, foreign})
}
