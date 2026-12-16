package controller

import (
⏩	▶controller_name◀ "▶Service➡Module≔◀/api/controller/▶controller-name◀"⏪
	"▶Service➡Module≔◀/client"
	"▶Service➡Module≔◀/repository"

	"github.com/labstack/echo/v4"
)

func New(server *echo.Echo, rep *repository.Repositories▶⬇Service➡HasClients↔, clients *client.Clients◀) {
⏩	▶controller_name◀.New(server, rep▶Service➡HasClients↔, clients◀)⏪
}
