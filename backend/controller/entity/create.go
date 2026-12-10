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

	err = c.rep.ChangeTables(service, func() error {
		entity, err := models.NewEntity(service, req.Id, req.Name, req.LinkTables)
		if err != nil {
			return err
		}

		c.rep.CreateEntity(entity)
		for _, attr := range entity.MustAttributes() {
			c.rep.CreateAttribute(attr)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.EntityCreate{}, nil
}
