package dto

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

func (c *Create) Handle(ctx context.Context, req request.DtoCreate) (*response.DtoCreate, error) {
	controller, err := c.rep.Controller(req.ControllerId)
	if err != nil {
		return nil, err
	}

	dto, err := models.NewDto(controller, req.Id, req.Name)
	if err != nil {
		return nil, err
	}

	c.rep.CreateDto(dto)

	if err := controller.Service().Flush(); err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.DtoCreate{}, nil
}
