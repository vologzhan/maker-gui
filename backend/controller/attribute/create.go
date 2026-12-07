package attribute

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

func (c *Create) Handle(ctx context.Context, req request.AttributeCreate) (*response.Success, error) {
	entity, err := c.repository.Entity(req.EntityId)
	if err != nil {
		return nil, err
	}

	attr, err := models.NewAttribute(entity, req.Id, req.NameDb, req.TypeDb, req.Default, req.FkTable, req.FkType, req.Nullable, req.PrimaryKey)
	if err != nil {
		return nil, err
	}

	c.repository.CreateAttribute(attr)

	service := entity.Service()

	// todo sql

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
