package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Migrate struct {
	rep *repository.Repositories
}

func (c *Migrate) Handle(ctx context.Context, req request.ServiceMigrate) (*http.Empty, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}

	if err := c.rep.MigrateUp(ctx, service); err != nil {
		return nil, err
	}

	return nil, nil
}
