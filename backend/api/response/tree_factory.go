package response

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker-gui/util/optional"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

func NewTreeGet(tree *repository.Tree) *TreeGet {
	return &TreeGet{
		Templates:   tree.Templates,
		Services:    mapSlice(tree.Services, NewTreeService),
		FieldTypes:  append(slices.Clone(typeconv.Scalars), typeconv.Object),
		ColumnTypes: typeconv.ColumnTypes,
	}
}

func NewTreeService(n *repository.ServiceNode) *TreeService {
	return &TreeService{
		Id:            n.Id,
		Name:          n.Values.Name,
		SavedName:     saved(n.Saved, func(v models.ServiceValues) string { return v.Name }),
		Template:      n.Values.Template,
		HasEntities:   n.Caps.Entities,
		HasApi:        n.Caps.Api,
		HasMigrations: n.Caps.Migrations,
		HasDocker:     n.HasDocker,
		Fixed:         n.Fixed,
		Entities:      mapSlice(n.Entities, NewTreeEntity),
		Controllers:   mapSlice(n.Controllers, NewTreeController),
		Requests:      mapSlice(n.Requests, NewTreeDtoFile),
		Responses:     mapSlice(n.Responses, NewTreeDtoFile),
		Migration:     NewTreeMigration(n.Migration),
		Draft:         n.Draft,
		Errors:        FieldErrors(n.Errors),
		HasClients:    n.Caps.Clients,
		Clients:       mapSlice(n.Clients, NewTreeClient),
	}
}

func NewTreeEntity(n *repository.EntityNode) *TreeEntity {
	return &TreeEntity{
		Id:          n.Id,
		Name:        n.Values.Name,
		SavedName:   saved(n.Saved, func(v models.EntityValues) string { return v.Name }),
		M2m:         n.Values.M2m,
		LinkColumns: append([]uuid.UUID{}, n.Values.LinkColumns...),
		LinkTables:  n.Values.LinkTables,
		Attributes:  mapSlice(n.Attributes, NewTreeAttribute),
		Relations:   mapSlice(n.Relations, NewTreeRelation),
		Draft:       n.Draft,
		Errors:      FieldErrors(n.Errors),
	}
}

func NewTreeAttribute(n *repository.AttributeNode) *TreeAttribute {
	v := n.Values
	return &TreeAttribute{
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
		EkService:  v.Ek.Service,
		EkTable:    v.Ek.Table,
		EkColumn:   v.Ek.Column,
		EkType:     v.Ek.Type,
		Nullable:   v.Nullable,
		PrimaryKey: v.PrimaryKey,
		Unique:     v.Unique,
		Link:       v.Link,
		PkRow:      v.PkRow,
		Draft:      n.Draft,
		Errors:     FieldErrors(n.Errors),
	}
}

func NewTreeController(n *repository.ControllerNode) *TreeController {
	return &TreeController{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.ControllerValues) string { return v.Name }),
		Path:      n.Values.Path,
		Endpoints: mapSlice(n.Endpoints, NewTreeEndpoint),
		Draft:     n.Draft,
		Errors:    FieldErrors(n.Errors),
	}
}

func NewTreeEndpoint(n *repository.EndpointNode) *TreeEndpoint {
	return &TreeEndpoint{
		Id:         n.Id,
		Name:       n.Values.Name,
		SavedName:  saved(n.Saved, func(v models.EndpointValues) string { return v.Name }),
		Method:     n.Values.Method,
		Path:       n.Values.Path,
		FullPath:   n.FullPath,
		Draft:      n.Draft,
		SourceId:   optional.Pointer(n.Source),
		RequestId:  optional.Pointer(n.Values.Request),
		ResponseId: optional.Pointer(n.Values.Response),
		TimeoutMs:  n.Values.TimeoutMs,
		Retries:    n.Values.Retries,
		Errors:     FieldErrors(n.Errors),
	}
}

func NewTreeDto(n *repository.DtoNode) *TreeDto {
	return &TreeDto{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.DtoValues) string { return v.Name }),
		SourceId:  optional.Pointer(n.Source),
		Fields:    mapSlice(n.Fields, NewTreeField),
		Draft:     n.Draft,
		Errors:    FieldErrors(n.Errors),
	}
}

func NewTreeField(n *repository.FieldNode) *TreeField {
	v := n.Values
	return &TreeField{
		Id:         n.Id,
		Name:       v.Name,
		SavedName:  saved(n.Saved, func(v models.FieldValues) string { return v.Name }),
		Type:       v.Type.Name,
		Array:      v.Type.Array,
		Optional:   v.Type.Optional,
		DtoId:      optional.Pointer(v.Type.Dto),
		FromPath:   slices.Contains(v.Sources, typeconv.SourcePath),
		FromHeader: slices.Contains(v.Sources, typeconv.SourceHeader),
		FromBody:   slices.Contains(v.Sources, typeconv.SourceBody),
		FromQuery:  slices.Contains(v.Sources, typeconv.SourceQuery),
		Header:     v.Header,
		SourceId:   optional.Pointer(n.Source),
		Draft:      n.Draft,
		Errors:     FieldErrors(n.Errors),
	}
}

func NewTreeMigration(m *models.Migration) *TreeMigration {
	if m == nil {
		return nil
	}

	return &TreeMigration{Name: m.Name(), Up: m.Up(), Down: m.Down()}
}

// NewTreeRelation — связь для дерева. Заведомо условное автоимя (models.Warn*), пока не задано своё
// имя, уходит подсказкой с причиной предупреждения: поле имени пустое, в коде — автоимя.
func NewTreeRelation(n *repository.RelationNode) *TreeRelation {
	rel := n.Relation
	name, placeholder, warn := rel.Name, "", ""
	if rel.Warn != "" && rel.Name != "" && rel.Name == rel.AutoName {
		name, placeholder, warn = "", rel.AutoName, rel.Warn
	}

	return &TreeRelation{
		Id:          n.Id,
		Name:        name,
		Kind:        rel.Kind,
		Table:       rel.Target,
		JoinFrom:    rel.JoinFrom,
		JoinTo:      rel.JoinTo,
		Placeholder: placeholder,
		Warn:        warn,
		Errors:      FieldErrors(n.Errors),
	}
}

func NewTreeDtoFile(n *repository.DtoFileNode) *TreeDtoFile {
	return &TreeDtoFile{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.DtoFileValues) string { return v.Name }),
		Dtos:      mapSlice(n.Dtos, NewTreeDto),
		Draft:     n.Draft,
		Errors:    FieldErrors(n.Errors),
	}
}

func NewTreeStale(s models.Stale) *TreeStale {
	return &TreeStale{Kind: string(s.Kind), Change: string(s.Change), Text: s.Text}
}

func NewTreeClient(n *repository.ClientNode) *TreeClient {
	return &TreeClient{
		Id:        n.Id,
		Name:      n.Values.Name,
		SavedName: saved(n.Saved, func(v models.ClientValues) string { return v.Name }),
		Source:    n.Values.Source,
		SourceId:  optional.Pointer(n.Source),
		Url:       n.Values.Url,
		TimeoutMs: n.Values.TimeoutMs,
		Retries:   n.Values.Retries,
		Endpoints: mapSlice(n.Endpoints, NewTreeEndpoint),
		Requests:  mapSlice(n.Requests, NewTreeDtoFile),
		Responses: mapSlice(n.Responses, NewTreeDtoFile),
		Stale:     mapSlice(n.Stale, NewTreeStale),
		Draft:     n.Draft,
		Errors:    FieldErrors(n.Errors),
	}
}

func mapSlice[T, R any](items []T, f func(T) *R) []R {
	out := make([]R, len(items))
	for i, item := range items {
		out[i] = *f(item)
	}
	return out
}

// saved — строка значений узла на диске; "" — узел не записан.
func saved[V any](v *V, get func(V) string) string {
	if v == nil {
		return ""
	}

	return get(*v)
}
