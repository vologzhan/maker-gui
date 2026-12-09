package attribute

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.AttributeUpdate) (*response.AttributeUpdate, error) {
	values := models.AttributeValues{
		NameDb:     req.NameDb,
		TypeDb:     req.TypeDb,
		Default:    req.Default,
		FkTable:    req.FkTable,
		FkType:     req.FkType,
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
	}

	if err := put(c.rep, uuid.Nil, req.Id, values); err != nil {
		return nil, err
	}

	return &response.AttributeUpdate{}, nil
}
