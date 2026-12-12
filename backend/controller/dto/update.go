package dto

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

func (c *Update) Handle(ctx context.Context, req request.DtoUpdate) (*response.DtoUpdate, error) {
	errs, err := c.rep.PutDto(uuid.Nil, req.Id, models.DtoValues{Name: req.Name}, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.DtoUpdate{Errors: fieldErrors(errs)}, nil
}
