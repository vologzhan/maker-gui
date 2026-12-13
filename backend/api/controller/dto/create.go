package dto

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

func (c *Create) Handle(ctx context.Context, req request.DtoCreate) (*response.DtoCreate, error) {
	errs, err := c.rep.PutDto(req.FileId, req.Id, models.DtoValues{Name: req.Name}, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.DtoCreate{Errors: response.FieldErrors(errs)}, nil
}
