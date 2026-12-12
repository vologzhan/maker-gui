package entity

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.EntityCreate) (*response.EntityCreate, error) {
	v := models.EntityValues{Name: req.Name, M2m: len(req.LinkTables) > 0, LinkTables: req.LinkTables}
	errs, err := c.rep.PutEntity(req.ServiceId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.EntityCreate{Errors: fieldErrors(errs)}, nil
}

func fieldErrors(errs models.FieldErrors) []response.EntityFieldError {
	return models.MapFieldErrors(errs, func(e models.FieldError) response.EntityFieldError {
		return response.EntityFieldError{Name: e.Name, Message: e.Message}
	})
}
