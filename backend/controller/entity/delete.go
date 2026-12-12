package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.EntityDelete) (*response.EntityDelete, error) {
	entity, err := c.rep.Entity(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return &response.EntityDelete{}, nil
		}
		return nil, err
	}

	err = c.rep.ChangeTables(entity.Service(), func() error {
		if err := entity.Delete(); err != nil {
			return err
		}

		c.rep.DeleteEntity(entity)
		c.rep.DeleteDraft(req.Id)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &response.EntityDelete{}, nil
}
