package http

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/labstack/echo/v4"
)

type HandlerFunc[Req, Res any] func(ctx context.Context, req Req) (Res, error)

type validator interface {
	Validate() error
}

// дерево движка maker общее для всех запросов и не потокобезопасно
var mu sync.Mutex

type unlockKey struct{}

// Unlock досрочно отпускает общий мьютекс, под которым Handler выполняет handler.
// После Unlock handler не должен трогать дерево движка и модели: их уже может менять
// параллельный запрос. Повторный вызов и вызов вне Handler ничего не делают.
func Unlock(ctx context.Context) {
	if release, ok := ctx.Value(unlockKey{}).(func()); ok {
		release()
	}
}

func Handler[Req, Res any](h HandlerFunc[Req, Res]) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req Req
		if err := c.Bind(&req); err != nil {
			return err
		}

		if v, ok := any(req).(validator); ok {
			if err := v.Validate(); err != nil {
				return failure(c, err, http.StatusBadRequest)
			}
		}

		res, err := callLocked(c.Request().Context(), h, req)

		if err != nil {
			return failure(c, err, http.StatusInternalServerError)
		}

		return c.JSON(http.StatusOK, res)
	}
}

// fieldErrorsBody — ошибка, которая отдаётся телом ответа (ошибки полей).
type fieldErrorsBody interface {
	FieldErrorsBody() any
}

// failure отвечает на ошибку: ошибки полей — телом {"errors"}, остальные — {"message"};
// статус — у ошибки, если она его задаёт, иначе def.
func failure(c echo.Context, err error, def int) error {
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return httpErr
	}
	status := def
	var coded interface{ StatusCode() int }
	if errors.As(err, &coded) {
		status = coded.StatusCode()
	}
	var body fieldErrorsBody
	if errors.As(err, &body) {
		return c.JSON(status, body.FieldErrorsBody())
	}
	// текст ошибки нужен интерфейсу, чтобы показать причину
	return echo.NewHTTPError(status, err.Error())
}

// callLocked выполняет h под общим мьютексом; h может отпустить его раньше через Unlock
func callLocked[Req, Res any](ctx context.Context, h HandlerFunc[Req, Res], req Req) (Res, error) {
	mu.Lock()
	release := sync.OnceFunc(mu.Unlock)
	defer release()
	return h(context.WithValue(ctx, unlockKey{}, release), req)
}
