package ▶controller_name◀

import (
	"▶service-name◀/repository"
	"▶service-name◀/util/http"

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	add(server.Group("▶⬇Controller➡Path≔◀"), rep)
}

// add регистрирует маршруты endpoint в группе контроллера.
func add(g *echo.Group, rep *repository.Repositories) {
⏩	g.Add(http.Method▶⬇Endpoint➡Method◀, "▶⬇Endpoint➡Path≔◀", http.Handler((&▶EndpointName◀{▶Endpoint➡DepsInit≔/* todo di */◀}).Handle))⏪
}
