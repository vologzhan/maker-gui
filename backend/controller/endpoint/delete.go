package endpoint

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.EndpointDelete) (*response.EndpointDelete, error) {
	if c.rep.DeleteDraft(req.Id) {
		return &response.EndpointDelete{}, nil
	}

	endpoint, err := c.rep.Endpoint(req.Id)
	if err != nil {
		return nil, err
	}

	if err := endpoint.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteEndpoint(endpoint)

	if err := endpoint.Controller().Service().Flush(); err != nil {
		return nil, err
	}

	return &response.EndpointDelete{}, nil
}
