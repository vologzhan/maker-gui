package service

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

func New(server *echo.Echo, rep *repository.Repository) {
	add(server.Group("/api/service"), rep)
}

// add регистрирует маршруты endpoint в группе контроллера.
func add(g *echo.Group, rep *repository.Repository) {
	g.Add(http.MethodPost, "", http.Handler((&Create{rep}).Handle))
	g.Add(http.MethodPut, "/:id", http.Handler((&Update{rep}).Handle))
	g.Add(http.MethodDelete, "/:id", http.Handler((&Delete{rep}).Handle))
	g.Add(http.MethodPost, "/reload", http.Handler((&Reload{rep}).Handle))
	g.Add(http.MethodPost, "/:id/migrate", http.Handler((&Migrate{rep}).Handle))
	g.Add(http.MethodGet, "/:id/containers", http.Handler((&Containers{rep}).Handle))
	g.Add(http.MethodPost, "/:id/compose-up", http.Handler((&ComposeUp{rep}).Handle))
	g.Add(http.MethodPost, "/:id/compose-down", http.Handler((&ComposeDown{rep}).Handle))
}
