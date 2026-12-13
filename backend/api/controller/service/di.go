package service

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/service")

	http.Add(g, http.MethodPost, "", (&Create{rep}).Handle)
	http.Add(g, http.MethodPut, "/:id", (&Update{rep}).Handle)
	http.Add(g, http.MethodDelete, "/:id", (&Delete{rep}).Handle)
	http.Add(g, http.MethodPost, "/reload", (&Reload{rep}).Handle)
	http.Add(g, http.MethodPost, "/:id/migrate", (&Migrate{rep}).Handle)
	http.Add(g, http.MethodGet, "/:id/containers", (&Containers{rep}).Handle)
	http.Add(g, http.MethodPost, "/:id/compose-up", (&ComposeUp{rep}).Handle)
	http.Add(g, http.MethodPost, "/:id/compose-down", (&ComposeDown{rep}).Handle)
}
