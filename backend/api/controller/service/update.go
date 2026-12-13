package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Update struct {
	rep *repository.Repositories
}

func (c *Update) Handle(ctx context.Context, req request.ServiceUpdate) (*response.ServiceUpdate, error) {
	errs, err := c.rep.PutService(req.Id, models.ServiceValues{Template: req.Template, Name: req.Name}, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.ServiceUpdate{Errors: response.FieldErrors(errs)}, nil
}
