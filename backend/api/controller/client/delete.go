package client

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Delete struct {
	rep *repository.Repositories
}

func (c *Delete) Handle(ctx context.Context, req request.ClientDelete) (*http.Empty, error) {
	return nil, c.rep.DeleteClient(req.Id)
}
