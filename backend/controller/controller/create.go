package controller

import (
	"context"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.ControllerCreate) (*response.ControllerCreate, error) {
	service, err := c.rep.Service(req.ServiceId)
	if err != nil {
		return nil, err
	}

	if err := checkNameFree(service, req.Name, nil); err != nil {
		return nil, err
	}

	controller, err := models.NewController(service, req.Id, req.Name)
	if err != nil {
		return nil, err
	}

	c.rep.CreateController(controller)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return &response.ControllerCreate{}, nil
}

func checkNameFree(service *models.Service, name string, self *models.Controller) error {
	existing, err := service.FindController(name)
	if err != nil {
		return err
	}
	if existing != nil && existing != self {
		return echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("controller '%s' already exists", name))
	}

	return nil
}
