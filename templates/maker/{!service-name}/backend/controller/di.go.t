package controller

import (
	"github.com/labstack/echo/v4"
⏩	▶controller_name◀ "github.com/vologzhan/maker-gui/backend/controller/▶controller-name◀"⏪
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
)

func New(server *echo.Echo, sets ...models.TemplateSet) {
	rep := repository.New(sets...)

⏩	▶controller_name◀.New(server, rep)⏪
}
