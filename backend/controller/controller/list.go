package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type List struct {
	rep *repository.Repository
}

func (c *List) Handle(ctx context.Context, req request.ControllerList) (*response.ControllerList, error) {
	service, err := c.rep.Service(req.ServiceId)
	if err != nil {
		return nil, err
	}

	controllers, err := service.Controllers()
	if err != nil {
		return nil, err
	}

	for _, controller := range controllers {
		c.rep.CreateController(controller)

		endpoints, err := controller.Endpoints()
		if err != nil {
			return nil, err
		}

		for _, e := range endpoints {
			c.rep.CreateEndpoint(e)
		}
	}

	return response.NewControllerList(controllers), nil
}
