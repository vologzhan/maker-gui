package endpoint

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

func (c *Create) Handle(ctx context.Context, req request.EndpointCreate) (*response.Success, error) {
	controller, err := c.rep.Controller(req.ControllerId)
	if err != nil {
		return nil, err
	}

	service := controller.Service()

	if err := checkNameFree(controller, req.Name, nil); err != nil {
		return nil, err
	}

	endpoint, err := models.NewEndpoint(controller, req.Id, req.Name, req.Method, req.Path)
	if err != nil {
		return nil, err
	}

	c.rep.CreateEndpoint(endpoint)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}

func checkNameFree(controller *models.Controller, name string, self *models.Endpoint) error {
	service := controller.Service()

	existing, err := service.FindEndpoint(controller, name)
	if err != nil {
		return err
	}
	if existing != nil && existing != self {
		msg := fmt.Sprintf("endpoint '%s' already exists in controller '%s'", name, existing.Controller().Name())
		if service.SharedTypes() {
			msg += ": request/response types share one package"
		}
		return echo.NewHTTPError(http.StatusConflict, msg)
	}

	return nil
}
