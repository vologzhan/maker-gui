package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	repository *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.EntityCreate) (*response.Success, error) {
	service, err := c.repository.Service(req.ServiceId)
	if err != nil {
		return nil, err
	}

	entity, err := models.NewEntity(service, req.Id, req.NameDb, req.NamePlural)
	if err != nil {
		return nil, err
	}

	c.repository.CreateEntity(entity)

	// todo sql

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
