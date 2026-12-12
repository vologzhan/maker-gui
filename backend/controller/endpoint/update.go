package endpoint

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.EndpointUpdate) (*response.EndpointUpdate, error) {
	v := models.EndpointValues{Name: req.Name, Method: req.Method, Path: req.Path}
	errs, err := c.rep.PutEndpoint(uuid.Nil, req.Id, v, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.EndpointUpdate{Errors: fieldErrors(errs)}, nil
}
