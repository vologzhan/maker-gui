package ▶controller_name◀

import (
	"context"
	"▶Service➡Module≔◀/api/request"
	"▶Service➡Module≔◀/api/response"
	"▶Service➡Module≔◀/util/http"
)

type ▶EndpointName◀ struct {
▶☰Endpoint➡Deps≔	// todo di◀
}

func (c *▶EndpointName◀) Handle(ctx context.Context, req ▶⬇Endpoint➡Request≔http.Empty◀) (*▶⬇Endpoint➡Response≔http.Empty◀, error) {
▶☰⬇Endpoint➡Body≔	panic("implement me") // todo◀
}
