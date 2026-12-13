package service

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Delete struct {
	rep *repository.Repositories
}

func (c *Delete) Handle(ctx context.Context, req request.ServiceDelete) (*http.Empty, error) {
	service, err := c.rep.Service(req.Id)
	if err != nil {
		if c.rep.DeleteDraft(req.Id) {
			return nil, nil
		}
		return nil, err
	}

	if err := service.Delete(); err != nil {
		return nil, err
	}

	c.rep.DeleteService(service)
	c.rep.DeleteDraft(req.Id)

	if err := service.Flush(); err != nil {
		return nil, err
	}

	return nil, nil
}
