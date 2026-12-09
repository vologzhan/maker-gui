package tree

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Get struct {
	rep *repository.Repository
}

func (c *Get) Handle(ctx context.Context, req request.TreeGet) (*response.TreeGet, error) {
	tree, err := c.rep.Tree()
	if err != nil {
		return nil, err
	}

	return &response.TreeGet{
		Templates:   tree.Templates,
		Services:    mapSlice(tree.Services, newService),
		FieldTypes:  typeconv.Scalars,
		ColumnTypes: typeconv.ColumnTypes,
	}, nil
}

func mapSlice[T, R any](items []T, f func(T) R) []R {
	out := make([]R, len(items))
	for i, item := range items {
		out[i] = f(item)
	}
	return out
}

func newService(n *repository.ServiceNode) response.TreeService {
	s := n.Service
	return response.TreeService{
		Id:             s.Id(),
		Name:           n.Name,
		Template:       n.Template,
		HasEntities:    s.HasEntities(),
		HasControllers: s.HasControllers(),
		HasFields:      s.HasFields(),
		HasMigrations:  s.HasMigrations(),
		RoutePaths:     s.HasRoutePaths(),
		SharedTypes:    s.SharedTypes(),
		Fixed:          n.Fixed,
		DefaultName:    n.DefaultName,
		Entities:       mapSlice(n.Entities, newEntity),
		Controllers:    mapSlice(n.Controllers, newController),
		Migration:      newMigration(n.Migration),
	}
}

func newMigration(m *models.Migration) *response.TreeMigration {
	if m == nil {
		return nil
	}

	return &response.TreeMigration{Name: m.Name(), Up: m.Up(), Down: m.Down()}
}

func newEntity(n *repository.EntityNode) response.TreeEntity {
	return response.TreeEntity{
		Id:          n.Entity.Id(),
		Name:        n.Entity.Name(),
		DefaultName: n.DefaultName,
		Attributes:  mapSlice(n.Attributes, newAttribute),
	}
}

func newAttribute(n *repository.AttributeNode) response.TreeAttribute {
	v := n.Values
	return response.TreeAttribute{
		Id:          n.Id,
		NameDb:      v.NameDb,
		Type:        v.Type.Name,
		Length:      v.Type.Length,
		Default:     v.Default,
		FkTable:     v.FkTable,
		FkType:      v.FkType,
		Nullable:    v.Nullable,
		PrimaryKey:  v.PrimaryKey,
		Draft:       n.Draft,
		Missing:     n.Missing,
		Error:       n.Error,
		DefaultName: n.DefaultName,
	}
}

func newController(n *repository.ControllerNode) response.TreeController {
	return response.TreeController{
		Id:          n.Controller.Id(),
		Name:        n.Controller.Name(),
		Path:        n.Controller.Path(),
		DefaultName: n.DefaultName,
		Endpoints:   mapSlice(n.Endpoints, newEndpoint),
		Dtos:        mapSlice(n.Dtos, newDto),
	}
}

func newEndpoint(n *repository.EndpointNode) response.TreeEndpoint {
	return response.TreeEndpoint{
		Id:          n.Id,
		Name:        n.Values.Name,
		Method:      n.Values.Method,
		Path:        n.Values.Path,
		FullPath:    n.FullPath,
		Draft:       n.Draft,
		Missing:     n.Missing,
		DefaultName: n.DefaultName,
		Request:     mapSlice(n.Request, newField),
		Response:    mapSlice(n.Response, newField),
	}
}

func newDto(n *repository.DtoNode) response.TreeDto {
	return response.TreeDto{
		Id:          n.Dto.Id(),
		Name:        n.Dto.Name(),
		DefaultName: n.DefaultName,
		Fields:      mapSlice(n.Fields, newField),
	}
}

func newField(n *repository.FieldNode) response.TreeField {
	v := n.Values
	return response.TreeField{
		Id:          n.Id,
		Name:        v.Name,
		Type:        v.Type.Name,
		Array:       v.Type.Array,
		Optional:    v.Type.Optional,
		Source:      v.Source,
		Draft:       n.Draft,
		Missing:     n.Missing,
		Error:       n.Error,
		DefaultName: n.DefaultName,
	}
}
