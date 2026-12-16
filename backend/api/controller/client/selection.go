package client

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Selection struct {
	rep *repository.Repositories
}

func (c *Selection) Handle(ctx context.Context, req request.ClientSelection) (*response.ClientSelection, error) {
	items := make([]models.SelectItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, models.SelectItem{Id: item.Id, Selected: item.Selected})
	}
	if err := c.rep.SelectClient(req.Id, items); err != nil {
		return nil, err
	}

	return response.NewClientSelection(), nil
}
