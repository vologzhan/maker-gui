package client

import (
	"context"

	"github.com/vologzhan/maker-gui/api/request"
	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

type Create struct {
	rep *repository.Repositories
}

func (c *Create) Handle(ctx context.Context, req request.ClientCreate) (*response.ClientCreate, error) {
	source := ""
	if req.SourceId != nil {
		var err error
		if source, err = c.rep.ClientSourceName(*req.SourceId); err != nil {
			return nil, err
		}
	}
	errs, err := c.rep.PutClient(req.ServiceId, req.Id, models.ClientValues{
		Name: req.Name, Source: source, ClientSettings: models.ClientSettings{Url: req.Url, TimeoutMs: models.DefaultTimeoutMs},
	}, repository.Creation(req.Draft))
	if err != nil {
		return nil, err
	}

	return response.NewClientCreate(errs), nil
}
