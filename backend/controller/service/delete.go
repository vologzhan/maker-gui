package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.ServiceDelete) (*response.ServiceDelete, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return &response.ServiceDelete{}, nil
		}
		return nil, err
	}

	if err := service.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteService(service)
	c.rep.DeleteDraft(req.Id)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return &response.ServiceDelete{}, nil
}
