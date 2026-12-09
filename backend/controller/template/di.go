package template

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

func New(server *echo.Echo, rep *repository.Repository) {
	g := server.Group("/api/template")

	g.Add(http.MethodGet, "", http.Handler((&Tree{rep}).Handle))
}
