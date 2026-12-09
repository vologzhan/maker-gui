package template

import (
	"context"
	"errors"

	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker/template"
)

type Tree struct {
	rep *repository.Repository
}

func (c *Tree) Handle(ctx context.Context, req request.TemplateTree) (*response.TemplateTree, error) {
	set, err := c.rep.Root(req.Set)
	if err != nil {
		return nil, err
	}

	root, err := rootDir(set.Template())
	if err != nil {
		return nil, err
	}

	return response.NewTemplateTree(root)
}

// rootDir поднимается от точки входа корневого namespace до директории без родителя.
func rootDir(tpl *template.Namespace) (*template.Dir, error) {
	if len(tpl.Entrypoints) == 0 {
		return nil, errors.New("template: root namespace has no entrypoints")
	}

	current, err := template.UpToFsNode(tpl.Entrypoints[0])
	if err != nil {
		return nil, err
	}

	for current.ParentFs() != nil {
		current = current.ParentFs()
	}

	root, ok := current.(*template.Dir)
	if !ok {
		return nil, errors.New("template: root is not a directory")
	}

	return root, nil
}
