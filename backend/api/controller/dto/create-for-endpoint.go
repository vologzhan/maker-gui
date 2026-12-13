package dto

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type CreateForEndpoint struct {
	rep *repository.Repositories
}

// Handle создаёт Dto и выбирает его у endpoint (№23); file_name не пусто — вместе с новым файлом file_id.
func (c *CreateForEndpoint) Handle(ctx context.Context, req request.DtoCreateForEndpoint) (*http.Empty, error) {
	err := c.rep.CreateEndpointDto(repository.EndpointDto{
		Endpoint: req.EndpointId,
		Section:  models.Section(req.Section),
		Dto:      req.Id,
		Name:     req.Name,
		File:     req.FileId,
		FileName: req.FileName,
	})

	return nil, err
}
