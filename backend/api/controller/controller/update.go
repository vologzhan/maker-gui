package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Update struct {
	rep *repository.Repositories
}

// Handle: linked в ответе — ничего не записано, нужен выбор по этому списку.
func (c *Update) Handle(ctx context.Context, req request.ControllerUpdate) (*response.ControllerUpdate, error) {
	v := models.ControllerValues{Name: req.Name, Path: req.Path}
	errs, list, err := c.rep.UpdateController(req.Id, v, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}

	return &response.ControllerUpdate{Errors: response.FieldErrors(errs), Linked: response.Links(list)}, nil
}
