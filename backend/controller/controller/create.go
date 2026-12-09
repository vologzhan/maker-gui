package controller

import (
	"context"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.ControllerCreate) (*response.ControllerCreate, error) {
	service, err := c.rep.Service(req.ServiceId)
	if err != nil {
		return nil, err
	}

	name, err := freeName(service, req.Name, nil)
	if err != nil {
		return nil, err
	}

	controller, err := models.NewController(service, req.Id, name)
	if err != nil {
		return nil, err
	}

	c.rep.CreateController(controller)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	c.rep.SetDefaultName(req.Id, req.Name == "")

	return &response.ControllerCreate{}, nil
}

// freeName — имя контроллера, не занятое другим контроллером сервиса; пустое — имя по умолчанию.
func freeName(service *models.Service, name string, self *models.Controller) (string, error) {
	return models.OrDefaultName(name, models.DefaultControllerName, func(name string) error {
		existing, err := service.FindController(name)
		if err != nil {
			return err
		}
		if existing != nil && existing != self {
			return models.Conflict("controller '%s' already exists", name)
		}

		return nil
	})
}
