package controller

import (
	"github.com/labstack/echo/v4"
	attribute "github.com/vologzhan/maker-gui/api/controller/attribute"
	client "github.com/vologzhan/maker-gui/api/controller/client"
	controller "github.com/vologzhan/maker-gui/api/controller/controller"
	dto "github.com/vologzhan/maker-gui/api/controller/dto"
	dto_file "github.com/vologzhan/maker-gui/api/controller/dto-file"
	endpoint "github.com/vologzhan/maker-gui/api/controller/endpoint"
	entity "github.com/vologzhan/maker-gui/api/controller/entity"
	field "github.com/vologzhan/maker-gui/api/controller/field"
	relation "github.com/vologzhan/maker-gui/api/controller/relation"
	service "github.com/vologzhan/maker-gui/api/controller/service"
	tree "github.com/vologzhan/maker-gui/api/controller/tree"
	"github.com/vologzhan/maker-gui/repository"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	service.New(server, rep)
	tree.New(server, rep)
	entity.New(server, rep)
	attribute.New(server, rep)
	controller.New(server, rep)
	endpoint.New(server, rep)
	dto.New(server, rep)
	field.New(server, rep)
	relation.New(server, rep)
	dto_file.New(server, rep)
	client.New(server, rep)
}
