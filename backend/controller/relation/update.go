package relation

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.RelationUpdate) (*response.RelationUpdate, error) {
	if err := c.rep.RenameRelation(req.Id, req.Name); err != nil {
		return nil, err
	}

	return &response.RelationUpdate{}, nil
}
