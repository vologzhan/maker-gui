package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// call описывает запрос к маршруту /x/:user_id или /x (path — адрес с query)
type call struct {
	path, body, contentType string
	header                  http.Header
}

// send отправляет запрос handler'у с запросом Req и возвращает то, что он получил
func send[Req any](t *testing.T, in call) (Req, *httptest.ResponseRecorder) {
	t.Helper()
	var got Req
	e := echo.New()
	for _, route := range []string{"/x", "/x/:user_id"} {
		Add(e.Group(""), MethodPost, route, func(_ context.Context, req Req) (*Empty, error) {
			got = req
			return nil, nil
		})
	}
	r := httptest.NewRequest(MethodPost, in.path, strings.NewReader(in.body))
	if in.header != nil {
		r.Header = in.header
	}
	if in.body != "" && in.contentType == "" {
		in.contentType = "application/json; charset=UTF-8"
	}
	if in.contentType != "" {
		r.Header.Set("Content-Type", in.contentType)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, r)
	return got, rec
}

// bound — send, который обязан пройти
func bound[Req any](t *testing.T, in call) Req {
	t.Helper()
	got, rec := send[Req](t, in)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	return got
}

func TestBindSourcePriority(t *testing.T) {
	type all struct {
		UserId string `path:"user_id" header:"User-Id" query:"user_id" json:"user_id"`
	}
	type noBody struct {
		UserId string `query:"user_id" json:"-"`
	}
	header := func() http.Header { return http.Header{"User-Id": {"header"}} }
	body := `{"user_id":"body"}`

	tests := map[string]struct {
		in   call
		want string
	}{
		"все четыре — path":        {call{path: "/x/path?user_id=query", header: header(), body: body}, "path"},
		"без path — header":        {call{path: "/x?user_id=query", header: header(), body: body}, "header"},
		"без header — body":        {call{path: "/x?user_id=query", body: body}, "body"},
		"body null — body":         {call{path: "/x?user_id=query", body: `{"user_id":null}`}, ""},
		"body без поля — query":    {call{path: "/x?user_id=query", body: `{"other":"body"}`}, "query"},
		"пустое тело — query":      {call{path: "/x?user_id=query"}, "query"},
		"ничего — пустое":          {call{path: "/x"}, ""},
		"пустая строка — значение": {call{path: "/x?user_id=", body: `{}`}, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, bound[all](t, tt.in).UserId)
		})
	}

	for _, key := range []string{"UserId", "user_id", "-"} {
		got := bound[noBody](t, call{path: "/x?user_id=query", body: `{"` + key + `":"body"}`})
		assert.Equal(t, "query", got.UserId, "json:\"-\", ключ %s", key)
	}
}

func TestBindBodyKeyMatchesLikeJson(t *testing.T) {
	type req struct {
		UserName string
		Title    string `json:",omitempty"`
		Label    string `json:"label,omitempty"`
		Dup      string `json:"dup"`
		Dash     string `json:"-,"`
		hidden   string
	}
	got := bound[req](t, call{path: "/x", body: `{"username":"u","Title":"t","LABEL":"l","DUP":"no","dup":"yes","Dup":"no","-":"d","hidden":"h"}`})
	assert.Equal(t, req{UserName: "u", Title: "t", Label: "l", Dup: "yes", Dash: "d"}, got)
}

// Значение старшего источника заменяет младшее целиком, а не дополняет его
func TestBindReplacesObjectWholly(t *testing.T) {
	type filter struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	type req struct {
		Filter filter `query:"filter" json:"filter"`
	}
	got := bound[req](t, call{path: `/x?filter=%7B%22a%22:1%7D`, body: `{"filter":{"b":2}}`})
	assert.Equal(t, filter{B: 2}, got.Filter)
}

func TestBindHeaderName(t *testing.T) {
	type req struct {
		UserId  string `header:""`
		TraceID string `header:""`
		Agent   string `header:"user-agent"`
		Other   string `query:"other"`
	}
	got := bound[req](t, call{path: "/x", header: http.Header{
		"User-Id": {"u"}, "Trace-Id": {"t"}, "User-Agent": {"curl"}, "Other": {"o"},
	}})
	assert.Equal(t, req{UserId: "u", TraceID: "t", Agent: "curl"}, got)
}

// Браузер склеивает повторы заголовка через запятую: срез получает все значения (№49)
func TestBindHeaderList(t *testing.T) {
	type req struct {
		Ids   []int           `header:"Ids"`
		Tags  *[]string       `header:"Tags"`
		Title string          `header:"Title"`
		Json  json.RawMessage `header:"Json"`
		Query []string        `query:"query"`
	}
	got := bound[req](t, call{path: "/x?query=a,b", header: http.Header{
		"Ids": {"1, 2", "3"}, "Tags": {"a ,b"}, "Title": {"a, b"}, "Json": {"[1, 2]"},
	}})
	assert.Equal(t, req{
		Ids: []int{1, 2, 3}, Tags: &[]string{"a", "b"}, Title: "a, b", Json: json.RawMessage("[1, 2]"), Query: []string{"a,b"},
	}, got)

	_, rec := send[req](t, call{path: "/x", header: http.Header{"Ids": {"1, a"}}})
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBindValueTypes(t *testing.T) {
	type object struct {
		A int `json:"a"`
	}
	type req struct {
		Int     int             `query:"int"`
		Uint    uint8           `query:"uint"`
		Float   float64         `query:"float"`
		Bool    bool            `query:"bool"`
		Id      uuid.UUID       `query:"id"`
		At      *time.Time      `query:"at"`
		Json    json.RawMessage `query:"json"`
		Object  *object         `query:"object"`
		Ids     []uuid.UUID     `query:"ids"`
		Ints    *[]int          `query:"ints"`
		Objects []object        `query:"objects"`
		None    *int            `query:"none"`
		Zero    int             `query:"zero"`
	}
	id := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	got := bound[req](t, call{path: "/x?int=-5&uint=7&float=1.5&bool=true&at=2026-01-02T03:04:05Z&zero=" +
		"&id=" + id.String() + "&ids=" + id.String() + "&ids=" + uuid.Nil.String() + "&ints=1&ints=2" +
		"&json=%7B%22k%22:1%7D&object=%7B%22a%22:1%7D&objects=%7B%22a%22:2%7D&objects=%7B%22a%22:3%7D"})
	assert.Equal(t, req{
		Int: -5, Uint: 7, Float: 1.5, Bool: true, Id: id, At: &at, Json: json.RawMessage(`{"k":1}`),
		Object: &object{1}, Ids: []uuid.UUID{id, uuid.Nil}, Ints: &[]int{1, 2}, Objects: []object{{2}, {3}},
	}, got)
}

// encodeURIComponent не кодирует «!», и echo отдаёт такой параметр пути незакодированным обратно
func TestBindPathIsUnescapedOnce(t *testing.T) {
	type req struct {
		UserId string `path:"user_id"`
	}
	for escaped, want := range map[string]string{
		"%D1%8F!": "я!", "a%2Fb": "a/b", "100%25": "100%", "100%25!": "100%!", "%2541": "%41",
	} {
		assert.Equal(t, want, bound[req](t, call{path: "/x/" + escaped}).UserId, escaped)
	}
}

func TestBindRejects(t *testing.T) {
	type req struct {
		UserId uuid.UUID `path:"user_id" json:"-"`
		Trace  bool      `header:"Trace" json:"-"`
		Limit  int8      `query:"limit" json:"-"`
		Uint   uint8     `query:"uint" json:"-"`
		Float  float32   `query:"float" json:"-"`
		Ints   []int     `query:"ints" json:"-"`
		Opt    *int      `query:"opt" json:"-"`
		Json   any       `query:"json" json:"-"`
		Owner  uuid.UUID `json:"owner_id"`
	}
	tests := map[string]struct {
		in    call
		code  int
		field string
	}{
		"path":          {call{path: "/x/abc"}, 400, "user_id: "},
		"header":        {call{path: "/x", header: http.Header{"Trace": {"abc"}}}, 400, "Trace: "},
		"query":         {call{path: "/x?limit=300"}, 400, "limit: "},
		"uint":          {call{path: "/x?uint=-1"}, 400, "uint: "},
		"float":         {call{path: "/x?float=a"}, 400, "float: "},
		"срез":          {call{path: "/x?ints=1&ints=a"}, 400, "ints: "},
		"указатель":     {call{path: "/x?opt=a"}, 400, "opt: "},
		"json":          {call{path: "/x?json=%7B"}, 400, "json: "},
		"body":          {call{path: "/x", body: `{"owner_id":"abc"}`}, 400, "owner_id: "},
		"не JSON":       {call{path: "/x", body: `{`}, 400, ""},
		"не объект":     {call{path: "/x", body: `[]`}, 400, ""},
		"другой тип":    {call{path: "/x", body: `{}`, contentType: "text/plain"}, 415, ""},
		"похожий тип":   {call{path: "/x", body: `{}`, contentType: "application/jsonp"}, 415, ""},
		"пустое другое": {call{path: "/x", contentType: "text/plain"}, 204, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, rec := send[req](t, tt.in)
			require.Equal(t, tt.code, rec.Code, rec.Body.String())
			if tt.field != "" {
				var body struct{ Message string }
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
				assert.True(t, strings.HasPrefix(body.Message, tt.field), body.Message)
			}
		})
	}
}

type brokenBody struct{ err error }

func (b brokenBody) Read([]byte) (int, error) { return 0, b.err }

// Ошибка чтения тела: статус middleware (лимит размера) сохраняется, остальное — 400
func TestBindBodyReadError(t *testing.T) {
	for want, err := range map[int]error{413: echo.ErrStatusRequestEntityTooLarge, 400: errors.New("cut")} {
		e := echo.New()
		e.POST("/x", Handler(func(_ context.Context, _ named) (*Empty, error) { return nil, nil }))
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/x", brokenBody{err}))
		assert.Equal(t, want, rec.Code)
	}
}

// Request Empty не разбирается, response *Empty — 204 без тела
func TestEmpty(t *testing.T) {
	_, rec := send[Empty](t, call{path: "/x", body: "не JSON", contentType: "text/plain"})
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())

	e := echo.New()
	e.GET("/ok", Handler(func(_ context.Context, _ Empty) (*named, error) { return &named{Name: "a"}, nil }))
	e.GET("/fail", Handler(func(_ context.Context, _ Empty) (*Empty, error) { return nil, errors.New("disk full") }))
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ok", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"name":"a"}`, rec.Body.String())
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/fail", nil))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

// Общий код maker-gui и сервисов шаблона go не расходится
func TestTemplateHasSameCode(t *testing.T) {
	for _, name := range []string{"bind.go", "add.go", "empty.go", "method.go", "client.go"} {
		own, err := os.ReadFile(name)
		require.NoError(t, err)
		template, err := os.ReadFile("../../../templates/go/{!service-name}/util/http/" + name + ".t")
		require.NoError(t, err)
		assert.Equal(t, string(own), string(template), name)
	}
}
