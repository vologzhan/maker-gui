package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.ControllerUpdate) (*response.ControllerUpdate, error) {
	controller, err := c.rep.Controller(req.Id)
	if err != nil {
		return nil, err
	}

	service := controller.Service()

	name, err := freeName(service, req.Name, controller)
	if err != nil {
		return nil, err
	}

	if err := controller.Update(name, req.Path); err != nil {
		return nil, err
	}

	if err := service.Flush(); err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.ControllerUpdate{}, nil
}
