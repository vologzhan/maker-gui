package tree

import (
	"context"

	"github.com/google/uuid"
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
	return response.TreeService{
		Id:             n.Id,
		Name:           n.Values.Name,
		SavedName:      saved(n.Saved, func(v models.ServiceValues) string { return v.Name }),
		Template:       n.Values.Template,
		HasEntities:    n.Caps.Entities,
		HasControllers: n.Caps.Controllers,
		HasFields:      n.Caps.Fields,
		HasMigrations:  n.Caps.Migrations,
		HasDocker:      n.HasDocker,
		Fixed:          n.Fixed,
		Entities:       mapSlice(n.Entities, newEntity),
		Controllers:    mapSlice(n.Controllers, newController),
		Migration:      newMigration(n.Migration),
		Draft:          n.Draft,
		Errors:         newErrors(n.Errors),
	}
}

// saved — строка значений узла на диске; "" — узел не записан.
func saved[V any](v *V, get func(V) string) string {
	if v == nil {
		return ""
	}

	return get(*v)
}

func newErrors(errs models.FieldErrors) []response.TreeFieldError {
	return mapSlice(errs, func(e models.FieldError) response.TreeFieldError {
		return response.TreeFieldError{Name: e.Name, Message: e.Message}
	})
}

func newMigration(m *models.Migration) *response.TreeMigration {
	if m == nil {
		return nil
	}

	return &response.TreeMigration{Name: m.Name(), Up: m.Up(), Down: m.Down()}
}

func newEntity(n *repository.EntityNode) response.TreeEntity {
	return response.TreeEntity{
		Id:          n.Id,
		Name:        n.Values.Name,
		SavedName:   saved(n.Saved, func(v models.EntityValues) string { return v.Name }),
		M2m:         n.Values.M2m,
		LinkColumns: append([]uuid.UUID{}, n.Values.LinkColumns...),
		LinkTables:  n.Values.LinkTables,
		Attributes:  mapSlice(n.Attributes, newAttribute),
		Relations:   mapSlice(n.Relations, newRelation),
		Draft:       n.Draft,
		Errors:      newErrors(n.Errors),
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
		Errors:      newErrors(n.Errors),
	}
}

func newAttribute(n *repository.AttributeNode) response.TreeAttribute {
	v := n.Values
	return response.TreeAttribute{
		Id:         n.Id,
		NameDb:     v.NameDb,
		SavedName:  saved(n.Saved, func(v models.AttributeValues) string { return v.NameDb }),
		SavedType:  saved(n.Saved, func(v models.AttributeValues) string { return v.Type.Name }),
		Type:       v.Type.Name,
		Length:     v.Type.Length,
		Default:    v.Default,
		FkTable:    v.FkTable,
		FkColumn:   v.FkColumn,
		FkType:     v.FkType,
		Nullable:   v.Nullable,
		PrimaryKey: v.PrimaryKey,
		Unique:     v.Unique,
		Link:       v.Link,
		PkRow:      v.PkRow,
		Draft:      n.Draft,
		Errors:     newErrors(n.Errors),
	}
}

func newController(n *repository.ControllerNode) response.TreeController {
	return response.TreeController{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.ControllerValues) string { return v.Name }),
		Path:      n.Values.Path,
		Endpoints: mapSlice(n.Endpoints, newEndpoint),
		Dtos:      mapSlice(n.Dtos, newDto),
		Draft:     n.Draft,
		Errors:    newErrors(n.Errors),
	}
}

func newEndpoint(n *repository.EndpointNode) response.TreeEndpoint {
	return response.TreeEndpoint{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.EndpointValues) string { return v.Name }),
		Method:    n.Values.Method,
		Path:      n.Values.Path,
		FullPath:  n.FullPath,
		Draft:     n.Draft,
		Request:   mapSlice(n.Request, newField),
		Response:  mapSlice(n.Response, newField),
		Errors:    newErrors(n.Errors),
	}
}

func newDto(n *repository.DtoNode) response.TreeDto {
	return response.TreeDto{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.DtoValues) string { return v.Name }),
		Fields:    mapSlice(n.Fields, newField),
		Draft:     n.Draft,
		Errors:    newErrors(n.Errors),
	}
}

func newField(n *repository.FieldNode) response.TreeField {
	v := n.Values
	return response.TreeField{
		Id:        n.Id,
		Name:      v.Name,
		SavedName: saved(n.Saved, func(v models.FieldValues) string { return v.Name }),
		Type:      v.Type.Name,
		Array:     v.Type.Array,
		Optional:  v.Type.Optional,
		Source:    v.Source,
		Draft:     n.Draft,
		Errors:    newErrors(n.Errors),
	}
}
