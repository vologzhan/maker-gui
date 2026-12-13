package dto_file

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

// Handle: linked в ответе — ничего не записано, нужен выбор по этому списку.
func (c *Update) Handle(ctx context.Context, req request.DtoFileUpdate) (*response.DtoFileUpdate, error) {
	errs, list, err := c.rep.UpdateDtoFile(req.Id, models.DtoFileValues{Name: req.Name}, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}

	return &response.DtoFileUpdate{Errors: response.FieldErrors(errs), Linked: response.Links(list)}, nil
}
