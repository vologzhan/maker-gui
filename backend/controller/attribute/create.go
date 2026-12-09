package attribute

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.AttributeCreate) (*response.AttributeCreate, error) {
	values := models.AttributeValues{
		NameDb:     req.NameDb,
		TypeDb:     req.TypeDb,
		Default:    req.Default,
		FkTable:    req.FkTable,
		FkType:     req.FkType,
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
	}

	if err := put(c.rep, req.EntityId, req.Id, values); err != nil {
		return nil, err
	}

	return &response.AttributeCreate{}, nil
}

// put создаёт или изменяет колонку; пока не заполнены обязательные значения,
// колонка — черновик в памяти, иначе изменения пишутся на диск.
func put(rep *repository.Repository, entityId, id uuid.UUID, values models.AttributeValues) error {
	attr, err := rep.PutAttribute(entityId, id, values)
	if err != nil || attr == nil {
		return err
	}

	return attr.Entity().Service().Flush()
}
