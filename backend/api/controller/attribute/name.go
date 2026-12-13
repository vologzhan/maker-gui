package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/repository"
)

type Name struct {
	rep *repository.Repositories
}

func (c *Name) Handle(ctx context.Context, req request.AttributeName) (*response.AttributeName, error) {
	name, err := c.rep.FkColumnName(req.EntityId, req.Id, req.FkTable)
	if err != nil {
		return nil, err
	}

	return &response.AttributeName{Name: name}, nil
}
