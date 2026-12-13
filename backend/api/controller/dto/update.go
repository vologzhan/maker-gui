package dto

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

// Handle переименовывает Dto и переносит его в файл file_id (пустой — файл прежний, №30). linked в ответе —
// ничего не записано, нужен выбор по этому списку.
func (c *Update) Handle(ctx context.Context, req request.DtoUpdate) (*response.DtoUpdate, error) {
	errs, list, err := c.rep.UpdateDto(req.FileId, req.Id, models.DtoValues{Name: req.Name}, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}

	return &response.DtoUpdate{Errors: response.FieldErrors(errs), Linked: response.Links(list)}, nil
}
