package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-gui/backend/models"
)

type empty struct{}

// longRequest запускает в фоне запрос к handler'у, который ждёт release;
// started закрывается, когда handler уже выполняется (и, если нужно, отпустил мьютекс)
func longRequest(t *testing.T, unlock bool) (started, release, done chan struct{}) {
	t.Helper()
	started, release, done = make(chan struct{}), make(chan struct{}), make(chan struct{})

	e := echo.New()
	e.POST("/a", Handler(func(ctx context.Context, _ empty) (empty, error) {
		if unlock {
			Unlock(ctx)
			Unlock(ctx) // повторное освобождение не паникует
		}
		close(started)
		<-release
		return empty{}, nil
	}))

	go func() {
		defer close(done)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/a", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("A: код %d", rec.Code)
		}
	}()
	<-started
	return started, release, done
}

// quickRequest шлёт запрос к другому handler'у и сообщает, когда он завершился
func quickRequest() <-chan int {
	res := make(chan int, 1)
	e := echo.New()
	e.POST("/b", Handler(func(_ context.Context, _ empty) (empty, error) {
		return empty{}, nil
	}))
	go func() {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/b", nil))
		res <- rec.Code
	}()
	return res
}

func TestUnlockLetsOtherRequestsRun(t *testing.T) {
	_, release, done := longRequest(t, true)

	select {
	case code := <-quickRequest():
		if code != http.StatusOK {
			t.Errorf("B: код %d", code)
		}
	case <-time.After(2 * time.Second):
		t.Error("B не завершился, пока A ждёт после Unlock")
	}

	close(release)
	<-done
}

func TestWithoutUnlockOtherRequestsWait(t *testing.T) {
	_, release, done := longRequest(t, false)

	b := quickRequest()
	select {
	case <-b:
		t.Error("B завершился, пока A держит мьютекс")
	case <-time.After(200 * time.Millisecond):
	}

	close(release)
	<-done
	select {
	case code := <-b:
		if code != http.StatusOK {
			t.Errorf("B: код %d", code)
		}
	case <-time.After(2 * time.Second):
		t.Error("B не завершился после A")
	}
}

func TestUnlockWithoutHandlerIsNoop(t *testing.T) {
	Unlock(context.Background())
}

type named struct {
	Name string `json:"name"`
}

func (n named) Validate() error {
	if n.Name == "" {
		return models.FieldErr("name", "required")
	}
	return nil
}

func post(e *echo.Echo, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	e.ServeHTTP(rec, req)
	return rec
}

func TestValidateFieldErrorsAnswer400WithErrors(t *testing.T) {
	e := echo.New()
	e.POST("/n", Handler(func(_ context.Context, req named) (empty, error) {
		return empty{}, nil
	}))

	rec := post(e, "/n", `{}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"errors":[{"name":"name","message":"required"}]}`, rec.Body.String())
}

func TestHandlerFieldErrorsAnswer400WithErrors(t *testing.T) {
	e := echo.New()
	e.POST("/t", Handler(func(_ context.Context, _ empty) (empty, error) {
		return empty{}, models.NameTaken("name_db", "column 'x' already exists")
	}))

	rec := post(e, "/t", `{}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"errors":[{"name":"name_db","message":"column 'x' already exists"}]}`, rec.Body.String())
}

func TestPlainErrorKeepsMessageBody(t *testing.T) {
	e := echo.New()
	e.POST("/p", Handler(func(_ context.Context, _ empty) (empty, error) {
		return empty{}, errors.New("disk full")
	}))

	rec := post(e, "/p", `{}`)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"message":"disk full"}`, rec.Body.String())
}
