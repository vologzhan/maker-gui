package controller_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Живая проверка (FAQ 29): два сервиса создаёт API maker-gui, рукописные обработчики и поле клиента
// дописываются так, как сделал бы человек; оба собираются и запускаются, order-service вызывает
// user-service по HTTP. Postgres не нужен: подключение ленивое.

const liveUserGet = `package user

import (
	"context"
	"strconv"
	"time"

	"github.com/vologzhan/user-service/api/request"
	"github.com/vologzhan/user-service/api/response"
)

type Get struct {
}

func (c *Get) Handle(ctx context.Context, req request.UserGet) (*response.User, error) {
	return &response.User{
		Id:      req.Id,
		Name:    req.Token + "/" + strconv.FormatBool(req.Verbose),
		Profile: response.Profile{BornAt: time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},
	}, nil
}
`

const liveUserCreate = `package user

import (
	"context"
	"time"

	"github.com/vologzhan/user-service/api/request"
	"github.com/vologzhan/user-service/api/response"
)

type Create struct {
}

func (c *Create) Handle(ctx context.Context, req request.UserCreate) (*response.User, error) {
	return &response.User{Id: 9, Name: req.Name, Profile: response.Profile{BornAt: time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)}}, nil
}
`

const liveUserMissing = `package user

import (
	"context"
	stdhttp "net/http"

	"github.com/labstack/echo/v4"
	"github.com/vologzhan/user-service/util/http"
)

type Missing struct {
}

func (c *Missing) Handle(ctx context.Context, req http.Empty) (*http.Empty, error) {
	return nil, echo.NewHTTPError(stdhttp.StatusNotFound, "no user")
}
`

const liveOrderGet = `package order

import (
	"context"

	"github.com/vologzhan/order-service/api/request"
	"github.com/vologzhan/order-service/api/response"
	user_service "github.com/vologzhan/order-service/client/user-service"
)

type Get struct {
	Users *user_service.Client
}

func (c *Get) Handle(ctx context.Context, req request.OrderGet) (*response.User, error) {
	res, err := c.Users.UserGet(ctx, user_service.UserGetRequest{Id: req.Id, Verbose: req.Verbose, Token: req.Token})
	if err != nil {
		return nil, err
	}
	return userView(res), nil
}
`

const liveOrderCreate = `package order

import (
	"context"

	"github.com/vologzhan/order-service/api/request"
	"github.com/vologzhan/order-service/api/response"
	user_service "github.com/vologzhan/order-service/client/user-service"
)

type Create struct {
	Users *user_service.Client
}

func (c *Create) Handle(ctx context.Context, req request.OrderCreate) (*response.User, error) {
	res, err := c.Users.UserCreate(ctx, user_service.UserCreateRequest{Name: req.Name})
	if err != nil {
		return nil, err
	}
	return userView(res), nil
}
`

const liveOrderMissing = `package order

import (
	"context"

	"github.com/vologzhan/order-service/util/http"
	user_service "github.com/vologzhan/order-service/client/user-service"
)

type Missing struct {
	Users *user_service.Client
}

func (c *Missing) Handle(ctx context.Context, req http.Empty) (*http.Empty, error) {
	_, err := c.Users.UserMissing(ctx, http.Empty{})
	return nil, err
}
`

const liveOrderProbe = `package order

import (
	"context"
	"errors"

	"github.com/vologzhan/order-service/api/response"
	user_service "github.com/vologzhan/order-service/client/user-service"
	"github.com/vologzhan/order-service/util/http"
)

type Probe struct {
	Users *user_service.Client
}

func (c *Probe) Handle(ctx context.Context, req http.Empty) (*response.Probe, error) {
	_, err := c.Users.UserMissing(ctx, http.Empty{})
	var re *http.ResponseError
	if !errors.As(err, &re) {
		return nil, err
	}
	return &response.Probe{Status: re.Status}, nil
}
`

const liveOrderUserView = `package order

import (
	"github.com/vologzhan/order-service/api/response"
	user_service "github.com/vologzhan/order-service/client/user-service"
)

func userView(res *user_service.UserResponse) *response.User {
	return &response.User{Id: res.Id, Name: res.Name, Profile: response.Profile{BornAt: res.Profile.BornAt}}
}
`

// liveServices создаёт user-service (endpoint с path, query, header, body, вложенным ответом и 4xx)
// и order-service с клиентом к нему, в котором выбраны все endpoint.
func liveServices(t *testing.T, dir string) *api {
	t.Helper()
	a := newAPI(t, dir)
	user := newNode(a, "/api/service", map[string]any{"name": "user-service"})
	ctl := newNode(a, "/api/controller/service/"+user, map[string]any{"name": "user"})
	requests, responses := apiFile(a, "requests", "user")["id"].(string), apiFile(a, "responses", "user")["id"].(string)

	get := newDto(a, requests, "user_get")
	newField(a, get, map[string]any{"name": "id", "type": "int", "from_path": true})
	newField(a, get, map[string]any{"name": "verbose", "type": "bool", "from_query": true})
	newField(a, get, map[string]any{"name": "token", "type": "string", "from_header": true})
	create := newDto(a, requests, "user_create")
	newField(a, create, map[string]any{"name": "name", "type": "string", "from_body": true})
	profile := newDto(a, responses, "profile")
	newField(a, profile, map[string]any{"name": "born_at", "type": "datetime"})
	userResp := newDto(a, responses, "user")
	newField(a, userResp, map[string]any{"name": "id", "type": "int"})
	newField(a, userResp, map[string]any{"name": "name", "type": "string"})
	newField(a, userResp, map[string]any{"name": "profile", "type": "object", "dto_id": profile})
	newNode(a, "/api/endpoint/controller/"+ctl, map[string]any{"name": "get", "method": "GET", "path": "/:id", "request_id": get, "response_id": userResp})
	newNode(a, "/api/endpoint/controller/"+ctl, map[string]any{"name": "create", "method": "POST", "path": "", "request_id": create, "response_id": userResp})
	newNode(a, "/api/endpoint/controller/"+ctl, map[string]any{"name": "missing", "method": "GET", "path": "/missing"})

	order := newNode(a, "/api/service", map[string]any{"name": "order-service"})
	octl := newNode(a, "/api/controller/service/"+order, map[string]any{"name": "order"})
	oreq := orderApiFile(a, "requests")
	oresp := orderApiFile(a, "responses")
	orderGet := newDto(a, oreq, "order_get")
	newField(a, orderGet, map[string]any{"name": "id", "type": "int", "from_path": true})
	newField(a, orderGet, map[string]any{"name": "verbose", "type": "bool", "from_query": true})
	newField(a, orderGet, map[string]any{"name": "token", "type": "string", "from_header": true})
	orderCreate := newDto(a, oreq, "order_create")
	newField(a, orderCreate, map[string]any{"name": "name", "type": "string", "from_body": true})
	oprofile := newDto(a, oresp, "profile")
	newField(a, oprofile, map[string]any{"name": "born_at", "type": "datetime"})
	oUser := newDto(a, oresp, "user")
	newField(a, oUser, map[string]any{"name": "id", "type": "int"})
	newField(a, oUser, map[string]any{"name": "name", "type": "string"})
	newField(a, oUser, map[string]any{"name": "profile", "type": "object", "dto_id": oprofile})
	probe := newDto(a, oresp, "probe")
	newField(a, probe, map[string]any{"name": "status", "type": "int"})
	newNode(a, "/api/endpoint/controller/"+octl, map[string]any{"name": "get", "method": "GET", "path": "/:id", "request_id": orderGet, "response_id": oUser})
	newNode(a, "/api/endpoint/controller/"+octl, map[string]any{"name": "create", "method": "POST", "path": "", "request_id": orderCreate, "response_id": oUser})
	newNode(a, "/api/endpoint/controller/"+octl, map[string]any{"name": "missing", "method": "GET", "path": "/missing"})
	newNode(a, "/api/endpoint/controller/"+octl, map[string]any{"name": "probe", "method": "GET", "path": "/probe", "response_id": probe})

	mustCreateClient(a, order)
	mustChoose(a, "+user/get", "+user/create", "+user/missing")
	return a
}

// orderApiFile — файл раздела order-service (requests или responses) с именем order.
func orderApiFile(a *api, section string) string {
	a.t.Helper()
	return byName(a.t, list(service(a, "order-service")[section]), "name", "order")["id"].(string)
}

// writeLive пишет рукописный код: обработчики и поле клиента в struct и New.
func writeLive(t *testing.T, dir string) {
	t.Helper()
	user, order := filepath.Join(dir, "user-service"), filepath.Join(dir, "order-service")
	files := map[string]string{
		filepath.Join(user, "api/controller/user/get.go"):         liveUserGet,
		filepath.Join(user, "api/controller/user/create.go"):      liveUserCreate,
		filepath.Join(user, "api/controller/user/missing.go"):     liveUserMissing,
		filepath.Join(order, "api/controller/order/get.go"):       liveOrderGet,
		filepath.Join(order, "api/controller/order/create.go"):    liveOrderCreate,
		filepath.Join(order, "api/controller/order/missing.go"):   liveOrderMissing,
		filepath.Join(order, "api/controller/order/probe.go"):     liveOrderProbe,
		filepath.Join(order, "api/controller/order/user_view.go"): liveOrderUserView,
	}
	for path, body := range files {
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	}
	di := filepath.Join(order, "api/controller/order/di.go")
	src := readFile(t, di)
	require.Contains(t, src, "/* todo di */")
	require.NoError(t, os.WriteFile(di, []byte(strings.ReplaceAll(src, "/* todo di */", "Users: clients.UserService")), 0o644))
}

// freePort — свободный порт; пока сервис не запущен, порт никто не занимает.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err)
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// startLive собирает сервис в бинарник и запускает его из его папки; процесс останавливается при
// выходе из теста в любом исходе.
func startLive(t *testing.T, dir, name, port string) {
	t.Helper()
	svc := filepath.Join(dir, name)
	bin := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = svc
	out, err := build.CombinedOutput()
	require.NoError(t, err, "go build %s:\n%s", name, out)

	var log bytes.Buffer
	cmd := exec.Command(bin)
	cmd.Dir = svc
	cmd.Stdout, cmd.Stderr = &log, &log
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	require.Eventually(t, func() bool {
		conn, err := net.Dial("tcp", "localhost:"+port)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 15*time.Second, 50*time.Millisecond, "%s не поднялся:\n%s", name, log.String())
}

func httpCall(t *testing.T, method, url, token string, body any) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Token", token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out map[string]any
	_ = json.Unmarshal(data, &out)
	return resp.StatusCode, out
}

func TestLiveServicesCallEachOther(t *testing.T) {
	if testing.Short() {
		t.Skip("собирает и запускает два сервиса")
	}
	dir := t.TempDir()
	a := liveServices(t, dir)
	writeLive(t, dir)

	userPort, orderPort := freePort(t), freePort(t)
	c := userServiceClient(a)
	a.ok("PUT", "/api/client/"+c["id"].(string), clientBody(c, map[string]any{"url": "http://localhost:" + userPort}))
	setPort(t, filepath.Join(dir, "user-service/.env"), userPort)
	setPort(t, filepath.Join(dir, "order-service/.env"), orderPort)
	assert.Contains(t, readFile(t, filepath.Join(dir, "order-service/.env")), "\nUSER_SERVICE_URL=http://localhost:"+userPort+"\n")

	goServiceBuild(t, filepath.Join(dir, "user-service"))
	goServiceBuild(t, filepath.Join(dir, "order-service"))
	startLive(t, dir, "user-service", userPort)
	startLive(t, dir, "order-service", orderPort)

	base := "http://localhost:" + orderPort + "/api/order"
	// path, query, header — в user-service; вложенный Dto ответа возвращается
	code, out := httpCall(t, "GET", base+"/7?verbose=true", "secret", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, map[string]any{
		"id": 7.0, "name": "secret/true", "profile": map[string]any{"born_at": "2000-01-02T00:00:00Z"},
	}, out)

	// body
	code, out = httpCall(t, "POST", base, "", map[string]any{"name": "ann"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, "ann", out["name"])
	assert.Equal(t, 9.0, out["id"])

	// 4xx из user-service: через errors.As доступна; возвращённая из обработчика как есть — 500
	code, out = httpCall(t, "GET", base+"/probe", "", nil)
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Equal(t, map[string]any{"status": 404.0}, out)
	code, _ = httpCall(t, "GET", base+"/missing", "", nil)
	assert.Equal(t, http.StatusInternalServerError, code)

	// переименование endpoint источника через окно (Rename): клиент следует, сборка ломается, правка руками
	reload(a)
	ctl := byName(t, list(service(a, "user-service")["controllers"]), "name", "user")
	ep := byName(t, list(ctl["endpoints"]), "name", "get")
	code, out = putLinked(a, "/api/endpoint/"+ep["id"].(string), map[string]any{
		"name": "fetch", "method": "GET", "path": "/:id", "request_id": ep["request_id"], "response_id": ep["response_id"],
	}, nil)
	require.Equal(t, http.StatusOK, code, "%v", out)

	order := filepath.Join(dir, "order-service")
	broken := exec.Command("go", "build", "./...")
	broken.Dir = order
	_, err := broken.CombinedOutput()
	require.Error(t, err, "после переименования вызов должен сломать сборку")

	handler := filepath.Join(order, "api/controller/order/get.go")
	require.NoError(t, os.WriteFile(handler, []byte(strings.NewReplacer(
		"UserGetRequest", "UserFetchRequest", "UserGet(", "UserFetch(",
	).Replace(liveOrderGet)), 0o644))
	goServiceBuild(t, order)
}

// setPort вписывает HTTP_PORT сервиса в его .env.
func setPort(t *testing.T, path, port string) {
	t.Helper()
	src := readFile(t, path)
	portLine := regexp.MustCompile(`(?m)^HTTP_PORT=\d+$`)
	require.Regexp(t, portLine, src)
	require.NoError(t, os.WriteFile(path, []byte(portLine.ReplaceAllString(src, "HTTP_PORT="+port)), 0o644))
}
