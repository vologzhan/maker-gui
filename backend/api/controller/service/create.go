package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Create struct {
	rep *repository.Repositories
}

func (c *Create) Handle(ctx context.Context, req request.ServiceCreate) (*response.ServiceCreate, error) {
	v := models.ServiceValues{Template: req.Template, Name: req.Name}
	errs, err := c.rep.PutService(req.Id, v, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return &response.ServiceCreate{Errors: response.FieldErrors(errs)}, nil
}
