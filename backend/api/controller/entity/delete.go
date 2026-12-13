package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/repository"
)

type Delete struct {
	rep *repository.Repositories
}

// Handle удаляет таблицу со связанными сущностями по выбору (TASK п. 4, №20): linked в ответе —
// ничего не записано, нужен выбор по этому списку. Черновик таблицы — тем же путём (№18).
func (c *Delete) Handle(ctx context.Context, req request.EntityDelete) (*response.EntityDelete, error) {
	list, err := c.rep.DeleteTable(req.Id, repository.LinkRequest{
		Preview: req.Preview, Version: req.Version, Choices: request.LinkChoices(req.Choices),
	})
	if err != nil {
		return nil, err
	}

	return &response.EntityDelete{Linked: response.Links(list)}, nil
}
