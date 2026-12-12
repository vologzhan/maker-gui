package field

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.FieldUpdate) (*response.FieldUpdate, error) {
	v := models.FieldValues{
		Name:   req.Name,
		Type:   typeconv.FieldType{Name: req.Type, Array: req.Array, Optional: req.Optional},
		Source: req.Source,
	}
	errs, err := c.rep.PutField(uuid.Nil, req.Id, v, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.FieldUpdate{Errors: fieldErrors(errs)}, nil
}
