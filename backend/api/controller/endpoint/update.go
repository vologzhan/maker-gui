package endpoint

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/optional"
)

type Update struct {
	rep *repository.Repositories
}

// Handle: linked в ответе — ничего не записано, нужен выбор по этому списку.
func (c *Update) Handle(ctx context.Context, req request.EndpointUpdate) (*response.EndpointUpdate, error) {
	v := models.EndpointValues{
		Name: req.Name, Method: req.Method, Path: req.Path,
		Request: optional.Value(req.RequestId), Response: optional.Value(req.ResponseId),
	}
	errs, list, err := c.rep.UpdateEndpoint(req.Id, v, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}

	return &response.EndpointUpdate{Errors: response.FieldErrors(errs), Linked: response.Links(list)}, nil
}
