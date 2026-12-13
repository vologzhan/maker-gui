package field

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/optional"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

type Create struct {
	rep *repository.Repositories
}

func (c *Create) Handle(ctx context.Context, req request.FieldCreate) (*response.FieldCreate, error) {
	v := models.FieldValues{
		Name:    req.Name,
		Type:    typeconv.FieldType{Name: req.Type, Dto: optional.Value(req.DtoId), Array: req.Array, Optional: req.Optional},
		Sources: typeconv.SourceFlags{Path: req.FromPath, Header: req.FromHeader, Body: req.FromBody, Query: req.FromQuery}.List(),
		Header:  req.Header,
	}
	errs, err := c.rep.PutField(req.ParentId, req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.FieldCreate{Errors: response.FieldErrors(errs)}, nil
}
