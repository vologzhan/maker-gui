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

func Handler[Req, Res any](h HandlerFunc[Req, Res]) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req Req
		if err := c.Bind(&req); err != nil {
			return err
		}

		if v, ok := any(req).(validator); ok {
			if err := v.Validate(); err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, err.Error())
			}
		}

		mu.Lock()
		res, err := h(c.Request().Context(), req)
		mu.Unlock()

		if err != nil {
			var httpErr *echo.HTTPError
			if errors.As(err, &httpErr) {
				return httpErr
			}
			// текст ошибки нужен интерфейсу, чтобы показать причину
			var coded interface{ StatusCode() int }
			if errors.As(err, &coded) {
				return echo.NewHTTPError(coded.StatusCode(), err.Error())
			}
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, res)
	}
}
