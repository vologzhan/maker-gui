package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.ServiceUpdate) (*response.ServiceUpdate, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}

	if err := service.Rename(req.Name); err != nil {
		return nil, err
	}

	if err := service.Flush(); err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.ServiceUpdate{}, nil
}
