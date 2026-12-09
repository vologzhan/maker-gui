package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Migrate struct {
	rep *repository.Repository
}

func (c *Migrate) Handle(ctx context.Context, req request.ServiceMigrate) (*response.ServiceMigrate, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}

	if err := c.rep.MigrateUp(ctx, service); err != nil {
		return nil, err
	}

	return &response.ServiceMigrate{}, nil
}
