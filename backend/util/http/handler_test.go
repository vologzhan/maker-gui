package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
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
