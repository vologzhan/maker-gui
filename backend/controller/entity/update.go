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

	if err := entity.Update(req.Name); err != nil {
		return nil, err
	}

	if err := entity.Service().Flush(); err != nil {
		return nil, err
	}

	return &response.EntityUpdate{}, nil
}
