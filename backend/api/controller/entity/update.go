package entity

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

// Handle сохраняет таблицу (шаг 7, №20): linked в ответе — ничего не записано, нужен выбор по
// этому списку.
func (c *Update) Handle(ctx context.Context, req request.EntityUpdate) (*response.EntityUpdate, error) {
	v := models.EntityValues{Name: req.Name, M2m: req.M2m, LinkColumns: req.LinkColumns, LinkTables: req.LinkTables}
	errs, list, err := c.rep.UpdateEntity(req.Id, v, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}

	return &response.EntityUpdate{Errors: response.FieldErrors(errs), Linked: response.Links(list)}, nil
}
