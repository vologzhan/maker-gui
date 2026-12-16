package http

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Empty — endpoint без запроса (Handle принимает Empty) или без ответа (возвращает *Empty).
type Empty struct{}

// respond отвечает res в JSON; *Empty — 204 без тела.
func respond(c echo.Context, res any) error {
	if _, ok := res.(*Empty); ok {
		return c.NoContent(http.StatusNoContent)
	}
	return c.JSON(http.StatusOK, res)
}
