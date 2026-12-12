package field

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.FieldDelete) (*response.FieldDelete, error) {
	field, err := c.rep.Field(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return &response.FieldDelete{}, nil
		}
		return nil, err
	}

	if err := field.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteField(field)
	c.rep.DeleteDraft(req.Id)

	if err := field.Controller().Service().Flush(); err != nil {
		return nil, err
	}

	return &response.FieldDelete{}, nil
}
