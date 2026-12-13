package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type ComposeUp struct {
	rep *repository.Repositories
}

func (c *ComposeUp) Handle(ctx context.Context, req request.ServiceComposeUp) (*http.Empty, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}
	dir := service.Dir()
	// `up -d` идёт до 5 минут: дерево больше не нужно, мьютекс отпускается
	http.Unlock(ctx)

	if err := models.ComposeUp(ctx, dir); err != nil {
		return nil, err
	}

	return nil, nil
}
