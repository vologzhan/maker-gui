package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type List struct {
	rep *repository.Repository
}

func (c *List) Handle(ctx context.Context, req request.ServiceList) (*response.ServiceList, error) {
	var all []*models.Service

	for _, root := range c.rep.Roots() {
		services, err := root.Services()
		if err != nil {
			return nil, err
		}

		for _, service := range services {
			c.rep.CreateService(service)
		}

		all = append(all, services...)
	}

	return response.NewServiceList(all), nil
}
