package endpoint

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/optional"
)

type Create struct {
	rep *repository.Repositories
}

func (c *Create) Handle(ctx context.Context, req request.EndpointCreate) (*response.EndpointCreate, error) {
	v := models.EndpointValues{
		Name: req.Name, Method: req.Method, Path: req.Path,
		Request: optional.Value(req.RequestId), Response: optional.Value(req.ResponseId),
		TimeoutMs: req.TimeoutMs, Retries: req.Retries,
	}
	errs, err := c.rep.PutEndpoint(req.ControllerId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return response.NewEndpointCreate(errs), nil
}
