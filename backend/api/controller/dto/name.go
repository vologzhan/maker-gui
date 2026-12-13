package dto

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Name struct {
	rep *repository.Repositories
}

// Handle — имя нового Dto по умолчанию (№25).
func (c *Name) Handle(ctx context.Context, req request.DtoName) (*response.DtoName, error) {
	name, err := c.rep.EndpointDtoName(req.EndpointId, models.Section(req.Section))
	if err != nil {
		return nil, err
	}

	return &response.DtoName{Name: name}, nil
}
