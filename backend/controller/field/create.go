package field

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.FieldCreate) (*response.FieldCreate, error) {
	v := models.FieldValues{
		Part:   models.Part(req.Part),
		Name:   req.Name,
		Type:   typeconv.FieldType{Name: req.Type, Array: req.Array, Optional: req.Optional},
		Source: req.Source,
	}
	errs, err := c.rep.PutField(req.ParentId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.FieldCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.FieldFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.FieldFieldError {
		return response.FieldFieldError{Name: e.Name, Message: e.Message}
	})
}
