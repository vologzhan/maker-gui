package attribute

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

type Update struct {
	rep *repository.Repositories
}

// Handle сохраняет колонку; у строки PK linked в ответе — ничего не записано, нужен выбор по
// этому списку (TASK п. 3, №20).
func (c *Update) Handle(ctx context.Context, req request.AttributeUpdate) (*response.AttributeUpdate, error) {
	v := models.AttributeValues{
		NameDb:     req.NameDb,
		Type:       typeconv.ColumnType{Name: req.Type, Length: req.Length},
		Default:    req.Default,
		FkTable:    req.FkTable,
		Ek:         models.EkRef{Service: req.EkService, Table: req.EkTable},
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
		Unique:     req.Unique,
	}
	errs, links, err := c.rep.UpdateAttribute(req.Id, v, repository.LinkRequest{Version: req.Version, Choices: request.LinkChoices(req.Choices)})
	if err != nil {
		return nil, err
	}
	return response.NewAttributeUpdate(errs, links), nil
}
