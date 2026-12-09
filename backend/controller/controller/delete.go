package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.ControllerDelete) (*response.ControllerDelete, error) {
	controller, err := c.rep.Controller(req.Id)
	if err != nil {
		return nil, err
	}

	// endpoint-ы нужны репозиторию, чтобы забыть их вместе с контроллером
	if _, err := controller.Endpoints(); err != nil {
		return nil, err
	}

	if err := controller.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteController(controller)

	if err := controller.Service().Flush(); err != nil {
		return nil, err
	}

	return &response.ControllerDelete{}, nil
}
