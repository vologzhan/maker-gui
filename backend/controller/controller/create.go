package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.ControllerCreate) (*response.ControllerCreate, error) {
	v := models.ControllerValues{Name: req.Name, Path: req.Path}
	errs, err := c.rep.PutController(req.ServiceId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.ControllerCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.ControllerFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.ControllerFieldError {
		return response.ControllerFieldError{Name: e.Name, Message: e.Message}
	})
}
