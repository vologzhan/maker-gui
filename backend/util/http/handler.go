package http

import (
	"context"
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
			return err
		}

		return c.JSON(http.StatusOK, res)
	}
}
