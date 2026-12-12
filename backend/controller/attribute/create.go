package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.AttributeCreate) (*response.AttributeCreate, error) {
	v := models.AttributeValues{
		NameDb:     req.NameDb,
		Type:       typeconv.ColumnType{Name: req.Type, Length: req.Length},
		Default:    req.Default,
		FkTable:    req.FkTable,
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
		Unique:     req.Unique,
	}
	errs, err := c.rep.PutAttribute(req.EntityId, req.Id, v, repository.PutDraft)
	if err != nil {
		return nil, err
	}

	return &response.AttributeCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.AttributeFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.AttributeFieldError {
		return response.AttributeFieldError{Name: e.Name, Message: e.Message}
	})
}
