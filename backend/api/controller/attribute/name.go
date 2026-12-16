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
	name, err := c.columnName(req)
	if err != nil {
		return nil, err
	}

	return response.NewAttributeName(name), nil
}

// columnName — имя колонки: EK на таблицу другого сервиса или FK на таблицу своего (FAQ 4).
func (c *Name) columnName(req request.AttributeName) (string, error) {
	if req.EkTable != "" {
		return c.rep.EkColumnName(req.EntityId, req.Id, req.EkService, req.EkTable)
	}

	return c.rep.FkColumnName(req.EntityId, req.Id, req.FkTable)
}
