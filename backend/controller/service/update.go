package service

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.ServiceUpdate) (*response.ServiceUpdate, error) {
	errs, err := c.rep.PutService(req.Id, models.ServiceValues{Template: req.Template, Name: req.Name}, repository.PutUpdate)
	if err != nil {
		return nil, err
	}

	return &response.ServiceUpdate{Errors: fieldErrors(errs)}, nil
}
