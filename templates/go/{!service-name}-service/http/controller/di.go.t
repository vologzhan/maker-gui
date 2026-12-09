package controller

import (
	"▶service-name◀-service/shared/postgres/repositories"
⏩	▶controllerName◀ "▶service-name◀-service/http/controller/▶controller-name◀"⏪

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, reps *repositories.Repositories) {
	// maker:keep-di-controllers
⏩	▶controllerName◀.New(server, reps)⏪
}
