package ▶controller_name◀

import (
	"▶service-name◀-service/http/util/http"
	"▶service-name◀-service/shared/postgres/repositories"

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, reps *repositories.Repositories) {
	routes := []http.Route{
		// maker:keep-endpoints
⏩		http.NewRoute(http.Method▶⬇Endpoint➡Method◀, "/▶⬇endpoint-name◀", (&▶EndpointName◀{reps}).Handle),⏪
	}

	http.Register(server, "/api/▶controller-name◀", routes...)
}
