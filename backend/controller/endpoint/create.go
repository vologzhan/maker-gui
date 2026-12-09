package endpoint

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Create struct {
	rep *repository.Repository
}

func (c *Create) Handle(ctx context.Context, req request.EndpointCreate) (*response.EndpointCreate, error) {
	controller, err := c.rep.Controller(req.ControllerId)
	if err != nil {
		return nil, err
	}

	values := models.EndpointValues{Name: req.Name, Method: req.Method, Path: req.Path}

	if err := put(c.rep, controller, req.ControllerId, req.Id, values); err != nil {
		return nil, err
	}

	return &response.EndpointCreate{}, nil
}

// put создаёт (controllerId — родитель) или изменяет (uuid.Nil) endpoint: пока
// не задан метод, endpoint — черновик в памяти, иначе изменения пишутся на диск.
func put(rep *repository.Repository, controller *models.Controller, controllerId, id uuid.UUID, values models.EndpointValues) error {
	if err := checkNameFree(rep, controller, values.Name, id); err != nil {
		return err
	}

	endpoint, err := rep.PutEndpoint(controllerId, id, values)
	if err != nil || endpoint == nil {
		return err
	}

	return controller.Service().Flush()
}

// checkNameFree — имя не занято другим endpoint (в сервисе с общими типами — во
// всём сервисе) и другим черновиком контроллера.
func checkNameFree(rep *repository.Repository, controller *models.Controller, name string, self uuid.UUID) error {
	service := controller.Service()

	existing, err := service.FindEndpoint(controller, name)
	if err != nil {
		return err
	}
	if existing != nil && existing.Id() != self {
		msg := fmt.Sprintf("endpoint '%s' already exists in controller '%s'", name, existing.Controller().Name())
		if service.SharedTypes() {
			msg += ": request/response types share one package"
		}
		return echo.NewHTTPError(http.StatusConflict, msg)
	}

	for _, d := range rep.EndpointDrafts(controller.Id()) {
		if d.Id != self && d.Values.Name == name {
			return echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("endpoint '%s' already exists in controller '%s'", name, controller.Name()))
		}
	}

	return nil
}
