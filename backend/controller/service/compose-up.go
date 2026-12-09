package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

type ComposeUp struct {
	rep *repository.Repository
}

func (c *ComposeUp) Handle(ctx context.Context, req request.ServiceComposeUp) (*response.ServiceComposeUp, error) {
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

	return &response.ServiceComposeUp{}, nil
}
