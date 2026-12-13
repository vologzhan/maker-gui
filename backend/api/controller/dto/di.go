package dto

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/dto")

	http.Add(g, http.MethodPost, "/file/:file_id", (&Create{rep}).Handle)
	http.Add(g, http.MethodPut, "/:id", (&Update{rep}).Handle)
	http.Add(g, http.MethodDelete, "/:id", (&Delete{rep}).Handle)
	http.Add(g, http.MethodPost, "/endpoint/:endpoint_id", (&CreateForEndpoint{rep}).Handle)
	http.Add(g, http.MethodPost, "/name", (&Name{rep}).Handle)
}
