package relation

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/relation")

	http.Add(g, http.MethodPut, "/:id", (&Update{rep}).Handle)
}
