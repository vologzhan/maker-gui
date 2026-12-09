package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.AttributeDelete) (*response.AttributeDelete, error) {
	if c.rep.DeleteDraft(req.Id) {
		return &response.AttributeDelete{}, nil
	}

	attr, err := c.rep.Attribute(req.Id)
	if err != nil {
		return nil, err
	}

	err = c.rep.ChangeTables(attr.Entity().Service(), func() error {
		if err := attr.Delete(); err != nil {
			return err
		}

		c.rep.DeleteAttribute(attr)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &response.AttributeDelete{}, nil
}
