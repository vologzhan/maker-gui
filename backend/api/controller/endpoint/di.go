package endpoint

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/endpoint")

	http.Add(g, http.MethodPost, "/controller/:controller_id", (&Create{rep}).Handle)
	http.Add(g, http.MethodPut, "/:id", (&Update{rep}).Handle)
	http.Add(g, http.MethodDelete, "/:id", (&Delete{rep}).Handle)
}
