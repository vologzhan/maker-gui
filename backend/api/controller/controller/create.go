package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Create struct {
	rep *repository.Repositories
}

func (c *Create) Handle(ctx context.Context, req request.ControllerCreate) (*response.ControllerCreate, error) {
	v := models.ControllerValues{Name: req.Name, Path: req.Path}
	errs, err := c.rep.PutController(req.ServiceId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.ControllerCreate{Errors: response.FieldErrors(errs)}, nil
}
