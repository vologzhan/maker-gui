package ▶controller_name◀

import (
	"context"

    "▶service-name◀/request"
    "▶service-name◀/response"
)

type ▶EndpointName◀ struct {
▶☰Endpoint➡Deps≔	// todo di◀
}

func (c *▶EndpointName◀) Handle(ctx context.Context, req request.▶ControllerName◀▶EndpointName◀) (*response.▶ControllerName◀▶EndpointName◀, error) {
▶☰Endpoint➡Body≔	panic("implement me") // todo◀
}
