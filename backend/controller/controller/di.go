package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

func New(server *echo.Echo, rep *repository.Repository) {
	g := server.Group("/api/controller")

	g.Add(http.MethodGet, "/service/:service-id", http.Handler((&List{rep}).Handle))
	g.Add(http.MethodPost, "/service/:service-id", http.Handler((&Create{rep}).Handle))
	g.Add(http.MethodPut, "/:id", http.Handler((&Update{rep}).Handle))
	g.Add(http.MethodDelete, "/:id", http.Handler((&Delete{rep}).Handle))
}
