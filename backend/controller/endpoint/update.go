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
	controller, err := c.controller(req.Id)
	if err != nil {
		return nil, err
	}

	values := models.EndpointValues{Name: req.Name, Method: req.Method, Path: req.Path}

	if err := put(c.rep, controller, uuid.Nil, req.Id, values); err != nil {
		return nil, err
	}

	return &response.EndpointUpdate{}, nil
}

// controller — контроллер endpoint или черновика endpoint.
func (c *Update) controller(id uuid.UUID) (*models.Controller, error) {
	if draft := c.rep.EndpointDraft(id); draft != nil {
		return c.rep.Controller(draft.ParentId)
	}

	endpoint, err := c.rep.Endpoint(id)
	if err != nil {
		return nil, err
	}

	return endpoint.Controller(), nil
}
