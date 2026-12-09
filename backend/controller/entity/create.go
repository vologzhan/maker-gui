package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.EntityCreate) (*response.EntityCreate, error) {
	service, err := c.rep.Service(req.ServiceId)
	if err != nil {
		return nil, err
	}

	entity, err := models.NewEntity(service, req.Id, req.Name)
	if err != nil {
		return nil, err
	}

	c.rep.CreateEntity(entity)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return &response.EntityCreate{}, nil
}
