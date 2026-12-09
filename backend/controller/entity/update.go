package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.EntityUpdate) (*response.EntityUpdate, error) {
	entity, err := c.rep.Entity(req.Id)
	if err != nil {
		return nil, err
	}

	err = c.rep.ChangeTables(entity.Service(), func() error {
		return entity.Update(req.Name)
	})
	if err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.EntityUpdate{}, nil
}
