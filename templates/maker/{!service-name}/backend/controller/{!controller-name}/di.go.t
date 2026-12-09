package ▶controller_name◀

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

func New(server *echo.Echo, rep *repository.Repository) {
	g := server.Group("▶⬇Controller➡Path◀")

⏩	g.Add(http.Method▶⬇Endpoint➡Method◀, "▶⬇Endpoint➡Path◀", http.Handler((&▶EndpointName◀{▶⬇Endpoint➡Deps◀}).Handle))⏪
}
