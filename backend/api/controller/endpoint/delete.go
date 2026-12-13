package endpoint

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Delete struct {
	rep *repository.Repositories
}

func (c *Delete) Handle(ctx context.Context, req request.EndpointDelete) (*http.Empty, error) {
	endpoint, err := c.rep.Endpoint(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return nil, nil
		}
		return nil, err
	}

	if err := endpoint.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteEndpoint(endpoint)
	c.rep.DeleteDraft(req.Id)

	if err := endpoint.Controller().Service().Flush(); err != nil {
		return nil, err
	}

	return nil, nil
}
