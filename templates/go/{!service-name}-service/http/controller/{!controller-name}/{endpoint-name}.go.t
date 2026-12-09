package ▶controller_name◀

import (
	"context"
	"▶service-name◀-service/http/request"
	"▶service-name◀-service/http/response"
	"▶service-name◀-service/shared/postgres/repositories"
)

type ▶EndpointName◀ struct {
	reps *repositories.Repositories
}

func (c *▶EndpointName◀) Handle(ctx context.Context, req request.▶EndpointName◀) (*response.▶EndpointName◀, error) {
	return &response.▶EndpointName◀{}, nil
}
