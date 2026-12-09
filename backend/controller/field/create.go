package field

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.FieldCreate) (*response.FieldCreate, error) {
	values := models.FieldValues{
		Part:   models.Part(req.Part),
		Name:   req.Name,
		Type:   typeconv.FieldType{Name: req.Type, Array: req.Array, Optional: req.Optional},
		Source: req.Source,
	}

	if err := put(c.rep, req.ParentId, req.Id, values); err != nil {
		return nil, err
	}

	return &response.FieldCreate{}, nil
}

// put создаёт или изменяет поле; пока не заполнены обязательные значения, поле —
// черновик в памяти, иначе изменения пишутся на диск. Пустое имя — имя по умолчанию.
func put(rep *repository.Repository, parentId, id uuid.UUID, values models.FieldValues) error {
	field, err := rep.PutField(parentId, id, values)
	if err == nil && field != nil {
		err = field.Controller().Service().Flush()
	}
	if err != nil {
		return err
	}

	rep.SetDefaultName(id, values.Name == "")

	return nil
}
