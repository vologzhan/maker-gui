package dto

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

func (c *Create) Handle(ctx context.Context, req request.DtoCreate) (*response.DtoCreate, error) {
	errs, err := c.rep.PutDto(req.ControllerId, req.Id, models.DtoValues{Name: req.Name}, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.DtoCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.DtoFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.DtoFieldError {
		return response.DtoFieldError{Name: e.Name, Message: e.Message}
	})
}
