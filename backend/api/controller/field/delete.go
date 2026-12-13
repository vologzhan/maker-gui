package field

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Delete struct {
	rep *repository.Repositories
}

func (c *Delete) Handle(ctx context.Context, req request.FieldDelete) (*http.Empty, error) {
	field, err := c.rep.Field(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return nil, nil
		}
		return nil, err
	}

	if err := field.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteField(field)
	c.rep.DeleteDraft(req.Id)

	if err := field.Dto().File().Service().Flush(); err != nil {
		return nil, err
	}

	return nil, nil
}
