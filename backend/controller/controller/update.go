package controller

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.ControllerUpdate) (*response.ControllerUpdate, error) {
	v := models.ControllerValues{Name: req.Name, Path: req.Path}
	errs, err := c.rep.PutController(uuid.Nil, req.Id, v, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.ControllerUpdate{Errors: fieldErrors(errs)}, nil
}
