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
	attr, err := c.rep.Attribute(req.Id)
	if err != nil {
		deleted, draftErr := c.rep.DeleteAttributeDraft(req.Id)
		if draftErr != nil {
			return nil, draftErr
		}
		if deleted {
			return &response.AttributeDelete{}, nil
		}
		return nil, err
	}

	err = c.rep.ChangeTables(attr.Entity().Service(), func() error {
		if err := attr.Delete(); err != nil {
			return err
		}

		// черновик записанной колонки уходит вместе с ней (FAQ 44)
		c.rep.DeleteDraft(req.Id)
		c.rep.DeleteAttribute(attr)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &response.AttributeDelete{}, nil
}
