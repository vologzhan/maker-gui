package ▶controller_name◀

import (
	"▶service-name◀/repository"
	"▶service-name◀/util/http"

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("▶⬇Controller➡Path◀")

	// maker:keep-di-endpoints
⏩	g.Add(http.Method▶⬇Endpoint➡Method◀, "▶⬇Endpoint➡Path◀", http.Handler((&▶EndpointName◀{/* todo di */}).Handle))⏪
}
