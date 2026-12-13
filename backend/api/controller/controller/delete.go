package controller

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/repository"
)

type Delete struct {
	rep *repository.Repositories
}

// Handle: linked в ответе — ничего не записано, нужен выбор по этому списку.
func (c *Delete) Handle(ctx context.Context, req request.ControllerDelete) (*response.ControllerDelete, error) {
	list, err := c.rep.DeleteControllerWithFiles(req.Id, repository.LinkRequest{
		Preview: req.Preview, Version: req.Version, Choices: request.LinkChoices(req.Choices),
	})
	if err != nil {
		return nil, err
	}

	return &response.ControllerDelete{Linked: response.Links(list)}, nil
}
