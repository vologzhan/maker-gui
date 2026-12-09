package ▶controller_name◀

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type ▶EndpointName◀ struct {
	rep *repository.Repository
}

func (c *▶EndpointName◀) Handle(ctx context.Context, req request.▶ControllerName◀▶EndpointName◀) (*response.▶ControllerName◀▶EndpointName◀, error) {
	return &response.▶ControllerName◀▶EndpointName◀{}, nil
}
