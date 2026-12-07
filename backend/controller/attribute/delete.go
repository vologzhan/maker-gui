package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	repository *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.AttributeDelete) (*response.Success, error) {
	attr, err := c.repository.Attribute(req.Id)
	if err != nil {
		return nil, err
	}

	err = attr.Delete()
	if err != nil {
		return nil, err
	}

	c.repository.DeleteAttribute(attr)

	service := attr.Entity().Service()

	// todo sql

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
