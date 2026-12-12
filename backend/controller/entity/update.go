package entity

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

// Handle сохраняет таблицу (шаг 7, №20): linked в ответе — ничего не записано, нужен выбор по
// этому списку.
func (c *Update) Handle(ctx context.Context, req request.EntityUpdate) (*response.EntityUpdate, error) {
	v := models.EntityValues{Name: req.Name, M2m: req.M2m, LinkColumns: req.LinkColumns, LinkTables: req.LinkTables}
	errs, list, err := c.rep.UpdateEntity(req.Id, v, linkRequest(false, req.Version, req.Choices))
	if err != nil {
		return nil, err
	}
	if list == nil {
		return &response.EntityUpdate{Errors: fieldErrors(errs)}, nil
	}

	return &response.EntityUpdate{Errors: []response.EntityFieldError{}, Linked: linked(*list)}, nil
}
