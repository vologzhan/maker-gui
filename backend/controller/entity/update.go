package entity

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

func (c *Update) Handle(ctx context.Context, req request.EntityUpdate) (*response.EntityUpdate, error) {
	v := models.EntityValues{Name: req.Name, M2m: req.M2m, LinkColumns: req.LinkColumns}
	errs, err := c.rep.PutEntity(uuid.Nil, req.Id, v, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.EntityUpdate{Errors: fieldErrors(errs)}, nil
}
