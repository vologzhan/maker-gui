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

	if err := attr.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteAttribute(attr)

	if err := attr.Entity().Service().Flush(); err != nil {
		return nil, err
	}

	return &response.AttributeDelete{}, nil
}
