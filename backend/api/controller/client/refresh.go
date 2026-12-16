package client

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/repository"
)

type Refresh struct {
	rep *repository.Repositories
}

func (c *Refresh) Handle(ctx context.Context, req request.ClientRefresh) (*response.ClientRefresh, error) {
	if err := c.rep.RefreshClient(req.Id); err != nil {
		return nil, err
	}

	return response.NewClientRefresh(), nil
}
