package service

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

func (c *Create) Handle(ctx context.Context, req request.ServiceCreate) (*response.ServiceCreate, error) {
	v := models.ServiceValues{Template: req.Template, Name: req.Name}
	errs, err := c.rep.PutService(req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.ServiceCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.ServiceFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.ServiceFieldError {
		return response.ServiceFieldError{Name: e.Name, Message: e.Message}
	})
}
