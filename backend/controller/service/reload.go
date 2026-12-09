package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Reload struct {
	rep *repository.Repository
}

func (c *Reload) Handle(ctx context.Context, req request.ServiceReload) (*response.ServiceReload, error) {
	if err := c.rep.Reload(); err != nil {
		return nil, err
	}

	return &response.ServiceReload{}, nil
}
