package attribute

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.AttributeUpdate) (*response.AttributeUpdate, error) {
	v := models.AttributeValues{
		NameDb:     req.NameDb,
		Type:       typeconv.ColumnType{Name: req.Type, Length: req.Length},
		Default:    req.Default,
		FkTable:    req.FkTable,
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
		Unique:     req.Unique,
	}
	errs, err := c.rep.PutAttribute(uuid.Nil, req.Id, v, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.AttributeUpdate{Errors: fieldErrors(errs)}, nil
}
