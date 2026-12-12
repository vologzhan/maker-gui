package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Name struct {
	rep *repository.Repository
}

func (c *Name) Handle(ctx context.Context, req request.AttributeName) (*response.AttributeName, error) {
	name, err := c.rep.FkColumnName(req.EntityId, req.Id, req.FkTable)
	if err != nil {
		return nil, err
	}

	return &response.AttributeName{Name: name}, nil
}
