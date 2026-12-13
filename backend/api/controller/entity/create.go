package entity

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

func (c *Create) Handle(ctx context.Context, req request.EntityCreate) (*response.EntityCreate, error) {
	v := models.EntityValues{Name: req.Name, M2m: len(req.LinkTables) > 0, LinkTables: req.LinkTables}
	errs, err := c.rep.PutEntity(req.ServiceId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.EntityCreate{Errors: response.FieldErrors(errs)}, nil
}
