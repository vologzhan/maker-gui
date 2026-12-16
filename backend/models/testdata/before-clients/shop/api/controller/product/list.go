package product

import (
	"context"

	"github.com/vologzhan/shop/util/http"
)

type List struct {
	// todo di
}

func (c *List) Handle(ctx context.Context, req http.Empty) (*http.Empty, error) {
	return nil, nil
}
