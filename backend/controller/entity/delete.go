package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.EntityDelete) (*response.EntityDelete, error) {
	entity, err := c.rep.Entity(req.Id)
	if err != nil {
		return nil, err
	}

	if err := entity.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteEntity(entity)

	if err := entity.Service().Flush(); err != nil {
		return nil, err
	}

	return &response.EntityDelete{}, nil
}
