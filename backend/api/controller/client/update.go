package client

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
func (c *Update) Handle(ctx context.Context, req request.ClientUpdate) (*response.ClientUpdate, error) {
	v := models.ClientValues{
		Name: req.Name, ClientSettings: models.ClientSettings{Url: req.Url, TimeoutMs: req.TimeoutMs, Retries: req.Retries},
	}
	errs, list, err := c.rep.UpdateClient(req.Id, v, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}

	return response.NewClientUpdate(errs, list), nil
}
