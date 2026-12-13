package field

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/optional"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

type Update struct {
	rep *repository.Repositories
}

func (c *Update) Handle(ctx context.Context, req request.FieldUpdate) (*response.FieldUpdate, error) {
	v := models.FieldValues{
		Name:    req.Name,
		Type:    typeconv.FieldType{Name: req.Type, Dto: optional.Value(req.DtoId), Array: req.Array, Optional: req.Optional},
		Sources: typeconv.SourceFlags{Path: req.FromPath, Header: req.FromHeader, Body: req.FromBody, Query: req.FromQuery}.List(),
		Header:  req.Header,
	}
	errs, err := c.rep.PutField(uuid.Nil, req.Id, v, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.FieldUpdate{Errors: response.FieldErrors(errs)}, nil
}
