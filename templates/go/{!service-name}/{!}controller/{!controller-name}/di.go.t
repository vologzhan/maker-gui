package ▶controller_name◀

import (
	"▶service-name◀/repository"
	"▶service-name◀/util/http"

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, rep *repository.Repositories) {
⏩	http.Add(server.Group("▶⬇Controller➡Path≔◀"), http.Method▶⬇Endpoint➡Method◀, "▶⬇Endpoint➡Path≔◀", (&▶EndpointName◀{▶Endpoint➡DepsInit≔/* todo di */◀}).Handle)⏪
}
