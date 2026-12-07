package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	repository *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.EntityDelete) (*response.Success, error) {
	entity, err := c.repository.Entity(req.Id)
	if err != nil {
		return nil, err
	}

	err = entity.Delete()
	if err != nil {
		return nil, err
	}

	c.repository.DeleteEntity(entity)

	service := entity.Service()

	// todo sql

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
