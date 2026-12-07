package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	repository *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.AttributeUpdate) (*response.Success, error) {
	attr, err := c.repository.Attribute(req.Id)
	if err != nil {
		return nil, err
	}

	err = attr.Update(req.NameDb, req.TypeDb, req.Default, req.FkTable, req.FkType, req.Nullable, req.PrimaryKey)
	if err != nil {
		return nil, err
	}

	service := attr.Entity().Service()

	// todo sql

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
