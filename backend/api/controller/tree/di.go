package tree

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/tree")

	http.Add(g, http.MethodGet, "", (&Get{rep}).Handle)
}
