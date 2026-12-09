package controller

import (
⏩	▶controller_name◀ "▶service-name◀/controller/▶controller-name◀"⏪
	"user-service/repository"

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, rep *repository.Repositories) {
⏩	▶controller_name◀.New(server, rep)⏪
}
