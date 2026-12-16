package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Containers struct {
	rep *repository.Repositories
}

func (c *Containers) Handle(ctx context.Context, req request.ServiceContainers) (*response.ServiceContainers, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}
	dir := service.Dir()
	// дальше только папка на диске: дерево не нужно, другие запросы не ждут docker
	http.Unlock(ctx)

	if !models.HasCompose(dir) {
		return response.NewServiceContainers(false, nil), nil
	}

	containers, err := models.ComposeContainers(ctx, dir)
	if err != nil {
		return nil, err
	}

	return response.NewServiceContainers(true, containers), nil
}
