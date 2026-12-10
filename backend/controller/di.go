package controller

import (
	"github.com/labstack/echo/v4"
	attribute "github.com/vologzhan/maker-gui/backend/controller/attribute"
	controller "github.com/vologzhan/maker-gui/backend/controller/controller"
	dto "github.com/vologzhan/maker-gui/backend/controller/dto"
	endpoint "github.com/vologzhan/maker-gui/backend/controller/endpoint"
	entity "github.com/vologzhan/maker-gui/backend/controller/entity"
	field "github.com/vologzhan/maker-gui/backend/controller/field"
	relation "github.com/vologzhan/maker-gui/backend/controller/relation"
	service "github.com/vologzhan/maker-gui/backend/controller/service"
	tree "github.com/vologzhan/maker-gui/backend/controller/tree"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
)

func New(server *echo.Echo, sets ...models.TemplateSet) {
	rep := repository.New(sets...)

	service.New(server, rep)
	tree.New(server, rep)
	entity.New(server, rep)
	attribute.New(server, rep)
	controller.New(server, rep)
	endpoint.New(server, rep)
	dto.New(server, rep)
	field.New(server, rep)
	relation.New(server, rep)
}
