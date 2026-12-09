package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

type Containers struct {
	rep *repository.Repository
}

func (c *Containers) Handle(ctx context.Context, req request.ServiceContainers) (*response.ServiceContainers, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		return nil, err
	}
	dir := service.Dir()
	// дальше только папка на диске: дерево не нужно, другие запросы не ждут docker
	http.Unlock(ctx)

	res := &response.ServiceContainers{Containers: []response.ServiceContainer{}}
	if !models.HasCompose(dir) {
		return res, nil
	}
	res.HasCompose = true

	containers, err := models.ComposeContainers(ctx, dir)
	if err != nil {
		return nil, err
	}
	for _, ct := range containers {
		res.Containers = append(res.Containers, response.ServiceContainer{Name: ct.Name, Status: ct.Status, Ports: ct.Ports})
	}

	return res, nil
}
