package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Delete struct {
	rep *repository.Repositories
}

func (c *Delete) Handle(ctx context.Context, req request.AttributeDelete) (*http.Empty, error) {
	attr, err := c.rep.Attribute(req.Id)
	if err != nil {
		deleted, draftErr := c.rep.DeleteAttributeDraft(req.Id)
		if draftErr != nil {
			return nil, draftErr
		}
		if deleted {
			return nil, nil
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

	return nil, nil
}
