package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type echoReq struct {
	ID    uuid.UUID `path:"id"`
	Name  string    `path:"name"`
	Q     []int     `query:"q"`
	Trace string    `header:"X-Trace"`
	Note  string    `json:"note"`
}

type echoRes struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Q     []int     `json:"q"`
	Trace string    `json:"trace"`
	Note  string    `json:"note"`
}

const echoPath = "/items/:id/files/:name"

func statusServer(t *testing.T, status int, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCallDeliversValuesToHandler(t *testing.T) {
	e := echo.New()
	e.POST("/items/:id/files/:name", Handler(func(_ context.Context, req echoReq) (*echoRes, error) {
		return &echoRes{ID: req.ID, Name: req.Name, Q: req.Q, Trace: req.Trace, Note: req.Note}, nil
	}))
	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)

	in := echoReq{ID: uuid.New(), Name: "a b", Q: []int{1, 2}, Trace: "t-1", Note: "hi"}
	out, err := Call[echoRes](context.Background(), NewClient(srv.URL), MethodPost, echoPath, in)
	require.NoError(t, err)
	assert.Equal(t, in.ID, out.ID)
	assert.Equal(t, in.Name, out.Name)
	assert.Equal(t, in.Q, out.Q)
	assert.Equal(t, in.Trace, out.Trace)
	assert.Equal(t, in.Note, out.Note)
}

func TestResponseErrorIsReturnedAndUpstreamErrorAnswers500(t *testing.T) {
	var hits atomic.Int32
	up := statusServer(t, http.StatusNotFound, &hits)
	c := NewClient(up.URL)

	_, err := Call[Empty](context.Background(), c, MethodGet, "/missing", Empty{})
	var re *ResponseError
	require.ErrorAs(t, err, &re)
	assert.Equal(t, http.StatusNotFound, re.Status)
	assert.Equal(t, MethodGet, re.Method)

	e := echo.New()
	e.GET("/proxy", Handler(func(ctx context.Context, _ Empty) (*Empty, error) {
		_, err := Call[Empty](ctx, c, MethodGet, "/missing", Empty{})
		return nil, err
	}))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/proxy", nil))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestRetriesFollowMethodAndStatus(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		status   int
		client   []Option
		call     []Option
		attempts int32
	}{
		{"GET 5xx retries by client setting", MethodGet, http.StatusInternalServerError, []Option{Retries(2)}, nil, 3},
		{"POST 5xx ignores client setting", MethodPost, http.StatusInternalServerError, []Option{Retries(2)}, nil, 1},
		{"PATCH 5xx retries by call setting only", MethodPatch, http.StatusInternalServerError, []Option{Retries(2)}, []Option{Retries(1)}, 2},
		{"GET 4xx is not retried", MethodGet, http.StatusNotFound, []Option{Retries(2)}, nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := statusServer(t, tt.status, &hits)
			_, err := Call[Empty](context.Background(), NewClient(srv.URL, tt.client...), tt.method, "/x", Empty{}, tt.call...)
			require.Error(t, err)
			assert.Equal(t, tt.attempts, hits.Load())
		})
	}
}

func TestRetryResendsBody(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		bodies = append(bodies, string(data))
		mu.Unlock()
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(srv.Close)

	in := echoReq{ID: uuid.New(), Name: "n", Note: "hi"}
	_, err := Call[Empty](context.Background(), NewClient(srv.URL), MethodPut, echoPath, in, Retries(1))
	require.NoError(t, err)
	mu.Lock()
	defer mu.Unlock()
	require.Len(t, bodies, 2)
	assert.JSONEq(t, `{"note":"hi"}`, bodies[0])
	assert.Equal(t, bodies[0], bodies[1])
}

func TestTimeoutAppliesToEachAttempt(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	t.Cleanup(srv.Close)

	_, err := Call[Empty](context.Background(), NewClient(srv.URL, Timeout(20*time.Millisecond)), MethodGet, "/x", Empty{}, Retries(1))
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Equal(t, int32(2), hits.Load())
}

func TestCancelStopsRetryPause(t *testing.T) {
	var hits atomic.Int32
	srv := statusServer(t, http.StatusInternalServerError, &hits)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(10*time.Millisecond, cancel)

	_, err := Call[Empty](ctx, NewClient(srv.URL, Retries(3)), MethodGet, "/x", Empty{})
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, int32(1), hits.Load())
}

func TestBadResponseIsNotRetried(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		if _, err := w.Write([]byte("{")); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)

	_, err := Call[echoRes](context.Background(), NewClient(srv.URL, Retries(2)), MethodGet, "/x", Empty{})
	require.Error(t, err)
	assert.Equal(t, int32(1), hits.Load())
}

func TestEmptyPathParamFailsBeforeSending(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(srv.Close)

	_, err := Call[Empty](context.Background(), NewClient(srv.URL), MethodPost, echoPath, echoReq{ID: uuid.New()})
	require.Error(t, err)
	assert.Equal(t, int32(0), hits.Load())
}

func TestNoContentIsEmptyStruct(t *testing.T) {
	srv := statusServer(t, http.StatusNoContent, new(atomic.Int32))
	out, err := Call[echoRes](context.Background(), NewClient(srv.URL), MethodDelete, "/x", Empty{})
	require.NoError(t, err)
	assert.Equal(t, echoRes{}, *out)
}

// Адрес правят и руками в .env: «/» на конце не даёт //path.
func TestTrailingSlashOfAddressIsIgnored(t *testing.T) {
	e := echo.New()
	e.GET("/item", Handler(func(context.Context, Empty) (*echoRes, error) { return &echoRes{Name: "ok"}, nil }))
	srv := httptest.NewServer(http.StripPrefix("/base", e))
	t.Cleanup(srv.Close)
	for _, suffix := range []string{"/base", "/base/", "/base//"} {
		out, err := Call[echoRes](context.Background(), NewClient(srv.URL+suffix), MethodGet, "/item", Empty{})
		require.NoError(t, err, suffix)
		assert.Equal(t, "ok", out.Name)
	}
}

type brokenText struct{}

func (brokenText) MarshalText() ([]byte, error) { return nil, errors.New("broken") }

// Запрос, который не собрать, — ошибка с именем поля, на сервер ничего не уходит.
func TestBadRequestFailsBeforeSending(t *testing.T) {
	var hits atomic.Int32
	srv := statusServer(t, http.StatusOK, &hits)
	for want, req := range map[string]any{
		"request must be a struct, got int": 1,
		"id: path parameter must have one value": struct {
			ID []int `path:"id"`
		}{[]int{1, 2}},
		"id: broken": struct {
			ID brokenText `path:"id"`
		}{},
		"q: broken": struct {
			Q []brokenText `query:"q"`
		}{[]brokenText{{}}},
		"X-Id: broken": struct {
			H brokenText `header:"X-Id"`
		}{},
		"note: json: unsupported type: chan int": struct {
			Note chan int `json:"note"`
		}{make(chan int)},
	} {
		_, err := Call[Empty](context.Background(), NewClient(srv.URL), MethodGet, "/item", req)
		assert.EqualError(t, err, want)
	}
	assert.Zero(t, hits.Load())
}

// Что уходит на сервер: поле — во все свои источники, nil и неэкспортированное — никуда, тело — только с полями тела.
func TestRequestParts(t *testing.T) {
	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r
		body, _ = io.ReadAll(r.Body)
	}))
	t.Cleanup(srv.Close)
	send := func(req any) {
		t.Helper()
		_, err := Call[Empty](context.Background(), NewClient(srv.URL), MethodGet, "/item", req)
		require.NoError(t, err)
	}

	send(struct {
		Q []int `query:"q"`
	}{[]int{}})
	assert.Equal(t, "/item", got.URL.RequestURI())

	send(nil)
	assert.Equal(t, []any{"/item", "", ""}, []any{got.URL.RequestURI(), string(body), got.Header.Get("Content-Type")})

	send(&struct {
		ID     int    `query:"id" header:"X-Id" json:"id"`
		Tags   []int  `header:"X-Tags"`
		Page   *int   `query:"page"`
		Hidden string `json:"-"`
		Plain  string
		Gone   *string
		secret string
	}{ID: 7, Tags: []int{1, 2}, Hidden: "h", Plain: "p", secret: "s"})
	assert.Equal(t, "/item?id=7", got.URL.RequestURI())
	assert.Equal(t, []string{"7", "1, 2"}, []string{got.Header.Get("X-Id"), got.Header.Get("X-Tags")})
	assert.JSONEq(t, `{"id":7,"Plain":"p"}`, string(body))
	assert.Equal(t, "application/json", got.Header.Get("Content-Type"))
}
