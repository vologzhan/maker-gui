package dto

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Update struct {
	rep *repository.Repository
}

func (c *Update) Handle(ctx context.Context, req request.DtoUpdate) (*response.DtoUpdate, error) {
	dto, err := c.rep.Dto(req.Id)
	if err != nil {
		return nil, err
	}

	if err := dto.Update(req.Name); err != nil {
		return nil, err
	}

	if err := dto.Controller().Service().Flush(); err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.DtoUpdate{}, nil
}
