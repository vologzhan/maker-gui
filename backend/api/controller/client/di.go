package client

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/client")

	http.Add(g, http.MethodPost, "/service/:service_id", (&Create{rep}).Handle)
	http.Add(g, http.MethodPut, "/:id", (&Update{rep}).Handle)
	http.Add(g, http.MethodPut, "/:id/selection", (&Selection{rep}).Handle)
	http.Add(g, http.MethodPost, "/:id/refresh", (&Refresh{rep}).Handle)
	http.Add(g, http.MethodDelete, "/:id", (&Delete{rep}).Handle)
}
