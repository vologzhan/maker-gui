package ▶controller_name◀

import (
	"context"

    "▶service-name◀/request"
    "▶service-name◀/response"
)

type ▶EndpointName◀ struct {
    // maker:keep-di-endpoint
	// todo di
}

func (c *▶EndpointName◀) Handle(ctx context.Context, req request.▶ControllerName◀▶EndpointName◀) (*response.▶ControllerName◀▶EndpointName◀, error) {
	panic("implement me") // todo
}
