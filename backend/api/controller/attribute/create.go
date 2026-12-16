package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

type Create struct {
	rep *repository.Repositories
}

func (c *Create) Handle(ctx context.Context, req request.AttributeCreate) (*response.AttributeCreate, error) {
	v := models.AttributeValues{
		NameDb:     req.NameDb,
		Type:       typeconv.ColumnType{Name: req.Type, Length: req.Length},
		Default:    req.Default,
		FkTable:    req.FkTable,
		Ek:         models.EkRef{Service: req.EkService, Table: req.EkTable},
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
		Unique:     req.Unique,
	}
	errs, err := c.rep.PutAttribute(req.EntityId, req.Id, v, repository.PutDraft)
	if err != nil {
		return nil, err
	}

	return response.NewAttributeCreate(errs), nil
}
