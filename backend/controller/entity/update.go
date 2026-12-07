package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	repository *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.EntityUpdate) (*response.Success, error) {
	entity, err := c.repository.Entity(req.Id)
	if err != nil {
		return nil, err
	}

	err = entity.Update(req.NameDb, req.NamePlural)
	if err != nil {
		return nil, err
	}

	service := entity.Service()

	// todo sql

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
