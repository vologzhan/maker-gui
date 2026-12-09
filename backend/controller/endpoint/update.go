package endpoint

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.EndpointUpdate) (*response.Success, error) {
	endpoint, err := c.rep.Endpoint(req.Id)
	if err != nil {
		return nil, err
	}

	service := endpoint.Controller().Service()

	if err := checkNameFree(endpoint.Controller(), req.Name, endpoint); err != nil {
		return nil, err
	}

	if err := endpoint.Update(req.Name, req.Method, req.Path); err != nil {
		return nil, err
	}

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return response.NewSuccess(), nil
}
