package service

import (
	"context"

	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Reload struct {
	rep *repository.Repositories
}

func (c *Reload) Handle(ctx context.Context, req http.Empty) (*http.Empty, error) {
	if err := c.rep.Reload(); err != nil {
		return nil, err
	}

	return nil, nil
}
