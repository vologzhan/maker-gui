package dto

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

func (c *Delete) Handle(ctx context.Context, req request.DtoDelete) (*response.DtoDelete, error) {
	dto, err := c.rep.Dto(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return &response.DtoDelete{}, nil
		}
		return nil, err
	}

	if err := dto.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteDto(dto)
	c.rep.DeleteDraft(req.Id)

	if err := dto.Controller().Service().Flush(); err != nil {
		return nil, err
	}

	return &response.DtoDelete{}, nil
}
