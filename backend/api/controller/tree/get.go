package tree

import (
	"context"

	"github.com/vologzhan/maker-gui/api/response"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/http"
)

type Get struct {
	rep *repository.Repositories
}

func (c *Get) Handle(ctx context.Context, req http.Empty) (*response.TreeGet, error) {
	tree, err := c.rep.Tree()
	if err != nil {
		return nil, err
	}

	return response.NewTreeGet(tree), nil
}
