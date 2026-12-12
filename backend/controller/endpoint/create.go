package endpoint

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.EndpointCreate) (*response.EndpointCreate, error) {
	v := models.EndpointValues{Name: req.Name, Method: req.Method, Path: req.Path}
	errs, err := c.rep.PutEndpoint(req.ControllerId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.EndpointCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.EndpointFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.EndpointFieldError {
		return response.EndpointFieldError{Name: e.Name, Message: e.Message}
	})
}
