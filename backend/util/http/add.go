package http

import "github.com/labstack/echo/v4"

// Add регистрирует маршрут method path в группе g.
func Add[Req, Res any](g *echo.Group, method, path string, h HandlerFunc[Req, Res]) {
	g.Add(method, path, Handler(h))
}
