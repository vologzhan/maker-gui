package dto_file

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

func (c *Create) Handle(ctx context.Context, req request.DtoFileCreate) (*response.DtoFileCreate, error) {
	v := models.DtoFileValues{Section: models.Section(req.Section), Name: req.Name}
	errs, err := c.rep.PutDtoFile(req.ServiceId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.DtoFileCreate{Errors: response.FieldErrors(errs)}, nil
}
