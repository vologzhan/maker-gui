package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

type ComposeDown struct {
	rep *repository.Repository
}

func (c *ComposeDown) Handle(ctx context.Context, req request.ServiceComposeDown) (*response.ServiceComposeDown, error) {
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

	return &response.ServiceComposeDown{}, nil
}
