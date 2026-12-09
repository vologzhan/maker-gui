package http

import "github.com/labstack/echo/v4"

type Route struct {
	Method  string
	Path    string
	Handler echo.HandlerFunc
}

func NewRoute[Req, Res any](method, path string, h HandlerFunc[Req, Res]) Route {
	return Route{method, path, Handler(h)}
}

func Register(server *echo.Echo, prefix string, routes ...Route) {
	g := server.Group(prefix)
	for _, r := range routes {
		g.Add(r.Method, r.Path, r.Handler)
	}
}
