package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.EntityUpdate) (*response.EntityUpdate, error) {
	entity, err := c.rep.Entity(req.Id)
	if err != nil {
		return nil, err
	}

	// смена связующей пары сбрасывает ручные имена m2m-сторон связки
	changed := false
	err = c.rep.ChangeTablesNames(entity.Service(), func() error {
		if err := entity.Update(req.Name); err != nil {
			return err
		}
		changed, err = entity.SetLinks(req.M2m, req.LinkColumns)
		return err
	}, func(names models.RelationNames) error {
		if changed {
			entity.ResetM2mNames(names)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &response.EntityUpdate{}, nil
}
