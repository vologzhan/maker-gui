package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type ComposeDown struct {
	rep *repository.Repositories
}

func (c *ComposeDown) Handle(ctx context.Context, req request.ServiceComposeDown) (*http.Empty, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}
	dir := service.Dir()
	// `down` может тянуть время на остановку контейнеров: дерево больше не нужно, мьютекс отпускается
	http.Unlock(ctx)

	if err := models.ComposeDown(ctx, dir); err != nil {
		return nil, err
	}

	return nil, nil
}
