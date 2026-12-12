package attribute

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

func New(server *echo.Echo, rep *repository.Repository) {
	add(server.Group("/api/attribute"), rep)
}

// add регистрирует маршруты endpoint в группе контроллера.
func add(g *echo.Group, rep *repository.Repository) {
	g.Add(http.MethodPost, "/entity/:entity_id", http.Handler((&Create{rep}).Handle))
	g.Add(http.MethodPost, "/name", http.Handler((&Name{rep}).Handle))
	g.Add(http.MethodPut, "/:id", http.Handler((&Update{rep}).Handle))
	g.Add(http.MethodDelete, "/:id", http.Handler((&Delete{rep}).Handle))
}
