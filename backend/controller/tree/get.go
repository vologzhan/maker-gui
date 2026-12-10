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
		M2m:         n.Entity.M2m(),
		Attributes:  mapSlice(n.Attributes, newAttribute),
		Relations:   mapSlice(n.Relations, newRelation),
	}
}

// newRelation — связь для дерева. Заведомо условное автоимя (models.Warn*), пока не задано своё
// имя, уходит подсказкой с причиной предупреждения: поле имени пустое, в коде — автоимя.
func newRelation(n *repository.RelationNode) response.TreeRelation {
	rel := n.Relation
	name, placeholder, warn := rel.Name, "", ""
	if rel.Warn != "" && rel.Name != "" && rel.Name == rel.AutoName {
		name, placeholder, warn = "", rel.AutoName, rel.Warn
	}

	return response.TreeRelation{
		Id:          n.Id,
		Name:        name,
		Kind:        rel.Kind,
		Table:       rel.Target,
		JoinFrom:    rel.JoinFrom,
		JoinTo:      rel.JoinTo,
		Placeholder: placeholder,
		Warn:        warn,
		Missing:     n.Missing,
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
		FkColumn:    v.FkColumn,
		FkType:      v.FkType,
		Nullable:    v.Nullable,
		PrimaryKey:  v.PrimaryKey,
		Unique:      v.Unique,
		Link:        v.Link,
		PkRow:       v.PkRow,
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
