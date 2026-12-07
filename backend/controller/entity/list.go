package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type List struct {
	repository *repository.Repository
}

func (c *List) Handle(ctx context.Context, req request.EntityList) (*response.EntityList, error) {
	service, err := c.repository.Service(req.ServiceId)
	if err != nil {
		return nil, err
	}

	entities, err := service.Entities()
	if err != nil {
		return nil, err
	}

	for _, entity := range entities {
		c.repository.CreateEntity(entity)

		attrs, err := entity.Attributes()
		if err != nil {
			return nil, err
		}

		for _, a := range attrs {
			c.repository.CreateAttribute(a)
		}
	}

	return response.NewEntityList(entities), nil
}
