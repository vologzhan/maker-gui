package service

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

func (c *Create) Handle(ctx context.Context, req request.ServiceCreate) (*response.ServiceCreate, error) {
	root, err := c.rep.Root(req.Template)
	if err != nil {
		return nil, err
	}

	service, err := models.NewService(root, req.Id, req.Name)
	if err != nil {
		return nil, err
	}

	c.rep.CreateService(service)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.ServiceCreate{}, nil
}
