package relation

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Update struct {
	rep *repository.Repositories
}

func (c *Update) Handle(ctx context.Context, req request.RelationUpdate) (*http.Empty, error) {
	if err := c.rep.RenameRelation(req.Id, req.Name); err != nil {
		return nil, err
	}

	return nil, nil
}
