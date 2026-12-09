package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/controller/attribute"
	"github.com/vologzhan/maker-gui/backend/controller/controller"
	"github.com/vologzhan/maker-gui/backend/controller/endpoint"
	"github.com/vologzhan/maker-gui/backend/controller/entity"
	"github.com/vologzhan/maker-gui/backend/controller/service"
	"github.com/vologzhan/maker-gui/backend/controller/template"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
)

func New(server *echo.Echo, sets ...models.TemplateSet) {
	rep := repository.New(sets...)

	service.New(server, rep)
	entity.New(server, rep)
	attribute.New(server, rep)
	controller.New(server, rep)
	endpoint.New(server, rep)
	template.New(server, rep)
}
