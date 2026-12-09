package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
)

type HandlerFunc[Req, Res any] func(ctx context.Context, req Req) (Res, error)

func Handler[Req, Res any](h HandlerFunc[Req, Res]) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req Req
		if err := c.Bind(&req); err != nil {
			return err
		}

		res, err := h(c.Request().Context(), req)

		if err != nil {
			var httpErr *echo.HTTPError
			if errors.As(err, &httpErr) {
				return httpErr
			}

			var coded interface{ StatusCode() int }
			if errors.As(err, &coded) {
				return echo.NewHTTPError(coded.StatusCode(), err.Error())
			}
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, res)
	}
}
