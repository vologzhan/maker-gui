package repository

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
	"github.com/vologzhan/maker/template"
)

func templateSet(t *testing.T, name, dir string) models.TemplateSet {
	t.Helper()
	tpl, err := template.New(os.DirFS("../../templates"), name)
	require.NoError(t, err)
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	return models.TemplateSet{Name: name, Template: tpl, Node: node, SrcDir: dir}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func mustTree(t *testing.T, rep *Repository) *Tree {
	t.Helper()
	tree, err := rep.Tree()
	require.NoError(t, err)
	return tree
}

func TestAttributeDraft(t *testing.T) {
	dir := t.TempDir()
	rep := New(templateSet(t, "go", dir))
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	entity, err := models.NewEntity(svc, uuid.New(), "product")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	modelPath := filepath.Join(dir, "shop-service/shared/postgres/models/product.go")

	mustTree(t, rep) // регистрирует модели

	id := uuid.New()
	attr, err := rep.PutAttribute(entity.Id(), id, models.AttributeValues{NameDb: "title"})
	require.NoError(t, err)
	assert.Nil(t, attr, "без type_db — черновик")

	attrs := mustTree(t, rep).Services[0].Entities[0].Attributes
	require.Len(t, attrs, 2, "колонка id создаётся с таблицей")
	assert.Equal(t, &AttributeNode{Id: id, Values: models.AttributeValues{NameDb: "title"}, Draft: true, Missing: []string{"type"}}, attrs[1])
	assert.NotContains(t, readText(t, modelPath), "Title")

	// изменение черновика без type_db: последние значения запомнены
	attr, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "title", Nullable: true})
	require.NoError(t, err)
	assert.Nil(t, attr)
	assert.Equal(t, models.AttributeValues{NameDb: "title", Nullable: true}, rep.AttributeDraft(id).Values)
	assert.Equal(t, entity.Id(), rep.AttributeDraft(id).ParentId)

	attr, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "title", Type: typeconv.ColumnType{Name: "text"}})
	require.NoError(t, err)
	require.NotNil(t, attr)
	require.NoError(t, svc.Flush())

	assert.Contains(t, readText(t, modelPath), "Title")
	attrs = mustTree(t, rep).Services[0].Entities[0].Attributes
	require.Len(t, attrs, 2)
	assert.Equal(t, id, attrs[1].Id, "тот же id")
	assert.False(t, attrs[1].Draft)
	assert.Empty(t, attrs[1].Missing)
	assert.Equal(t, "text", attrs[1].Values.Type.Name)
	assert.Nil(t, rep.AttributeDraft(id), "черновик снят")

	// настоящая колонка меняется на месте, очистить type_db нельзя
	_, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "title"})
	assertHTTPStatus(t, err, http.StatusBadRequest)
	attr, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "name", Type: typeconv.ColumnType{Name: "text"}})
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	assert.Contains(t, readText(t, modelPath), "Name ")
	assert.NotContains(t, readText(t, modelPath), "Title")
}

func assertHTTPStatus(t *testing.T, err error, status int) {
	t.Helper()
	var model interface{ StatusCode() int }
	if errors.As(err, &model) {
		assert.Equal(t, status, model.StatusCode(), err.Error())
		return
	}
	var coded *echo.HTTPError
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, status, coded.Code)
}

// makerShop — сервис maker shop с контроллером item, модели зарегистрированы деревом.
func makerShop(t *testing.T) (string, *Repository, *models.Service, *models.Controller) {
	t.Helper()
	dir := t.TempDir()
	rep := New(templateSet(t, "maker", dir))
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	ctl, err := models.NewController(svc, uuid.New(), "item")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	mustTree(t, rep)
	return dir, rep, svc, ctl
}

func TestEndpointAndFieldDrafts(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)

	epId := uuid.New()
	e, err := rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get", Path: "/:id"})
	require.NoError(t, err)
	assert.Nil(t, e)

	eps := mustTree(t, rep).Services[0].Controllers[0].Endpoints
	require.Len(t, eps, 1)
	assert.Equal(t, &EndpointNode{epId, models.EndpointValues{Name: "get", Path: "/:id"}, "/api/item/:id", true, []string{"method"}, false, []*FieldNode{}, []*FieldNode{}}, eps[0])

	e, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"})
	require.NoError(t, err)
	require.NotNil(t, e)
	require.NoError(t, svc.Flush())
	assert.Nil(t, rep.EndpointDraft(epId))

	// path-поле зарегистрировано
	req, err := e.Request()
	require.NoError(t, err)
	got, err := rep.Field(req[0].Id())
	require.NoError(t, err)
	assert.Same(t, req[0], got)

	fieldId := uuid.New()
	f, err := rep.PutField(epId, fieldId, models.FieldValues{Part: models.PartRequest, Name: "title", Type: scalarType("string")})
	require.NoError(t, err)
	assert.Nil(t, f, "без source — черновик")
	assert.Equal(t, models.PartRequest, rep.FieldDraft(fieldId).Values.Part)
	dto, err := models.NewDto(ctl, uuid.New(), "tag")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	propId := uuid.New()
	_, err = rep.PutField(uuid.Nil, propId, models.FieldValues{})
	assertHTTPStatus(t, err, http.StatusNotFound)

	mustTree(t, rep) // регистрирует DTO-тип
	_, err = rep.PutField(dto.Id(), propId, models.FieldValues{Part: models.PartDto, Name: "label"})
	require.NoError(t, err)
	tree := mustTree(t, rep)
	ctlNode := tree.Services[0].Controllers[0]
	request := ctlNode.Endpoints[0].Request
	require.Len(t, request, 2)
	assert.Equal(t, "id", request[0].Values.Name)
	assert.False(t, request[0].Draft)
	assert.Equal(t, &FieldNode{fieldId, models.FieldValues{Part: models.PartRequest, Name: "title", Type: scalarType("string")}, true, []string{"source"}, "", false}, request[1])
	require.Len(t, ctlNode.Dtos, 1)
	assert.Equal(t, []string{"type"}, ctlNode.Dtos[0].Fields[0].Missing)

	// изменение: часть берётся из черновика
	f, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "title", Type: scalarType("string"), Source: "body"})
	require.NoError(t, err)
	require.NotNil(t, f)
	require.NoError(t, svc.Flush())
	assert.Regexp(t, "Title +string +`json:\"title\"`", readText(t, filepath.Join(dir, "shop/backend/request/item.go")))

	// у настоящего узла обязательное поле не очищается
	_, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "title", Source: "body"})
	assertHTTPStatus(t, err, http.StatusBadRequest)
	_, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get"})
	assertHTTPStatus(t, err, http.StatusBadRequest)

	// смена path: path-поле id удалено, item_id зарегистрировано
	_, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:item_id"})
	require.NoError(t, err)
	_, err = rep.Field(req[0].Id())
	assert.Error(t, err, "удалённое path-поле забыто")

	assert.True(t, rep.DeleteDraft(propId))
	assert.False(t, rep.DeleteDraft(propId))
}

func TestOrphanDraftsDropped(t *testing.T) {
	_, rep, _, ctl := makerShop(t)

	draftId := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), draftId, models.EndpointValues{Name: "get"})
	require.NoError(t, err)

	require.NoError(t, rep.Reload())
	assert.NotNil(t, rep.EndpointDraft(draftId), "Reload сам черновики не удаляет")

	ctls := mustTree(t, rep).Services[0].Controllers
	require.Len(t, ctls, 1)
	assert.Empty(t, ctls[0].Endpoints, "у перечитанного контроллера новый id")
	assert.Nil(t, rep.EndpointDraft(draftId), "сирота отброшен")
}

func TestTreeOrderAndTemplates(t *testing.T) {
	dir := t.TempDir()
	self := filepath.Join(dir, "self")
	require.NoError(t, os.MkdirAll(self, 0o755))
	fixed := templateSet(t, "maker", dir)
	fixed.Only = "self"
	rep := New(templateSet(t, "go", dir), fixed)

	root, err := rep.Root("go")
	require.NoError(t, err)
	for _, name := range []string{"zoo", "alpha-shop"} {
		svc, err := models.NewService(root, uuid.New(), name)
		require.NoError(t, err)
		for _, entity := range []string{"user", "order"} {
			_, err := models.NewEntity(svc, uuid.New(), entity)
			require.NoError(t, err)
		}
		require.NoError(t, svc.Flush())
	}

	tree := mustTree(t, rep)
	assert.Equal(t, []string{"go"}, tree.Templates, "фиксированный набор не предлагается")

	var names []string
	for _, s := range tree.Services {
		names = append(names, s.Name+"/"+s.Template)
	}
	assert.Equal(t, []string{"alpha-shop/go", "self/maker", "zoo/go"}, names)
	assert.True(t, tree.Services[1].Fixed)
	assert.Equal(t, "order", tree.Services[0].Entities[0].Entity.Name())
	assert.Equal(t, "user", tree.Services[0].Entities[1].Entity.Name())
}

func TestFieldWithUnknownType(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)
	_, err := rep.PutEndpoint(ctl.Id(), uuid.New(), models.EndpointValues{Name: "list", Method: "GET"})
	require.NoError(t, err)
	require.NoError(t, svc.Flush())

	reqPath := filepath.Join(dir, "shop/backend/request/item.go")
	require.NoError(t, os.WriteFile(reqPath, []byte("package request\n\ntype ItemList struct {\n\tItems []Other `json:\"items\"`\n}\n"), 0o644))
	require.NoError(t, rep.Reload())

	fields := mustTree(t, rep).Services[0].Controllers[0].Endpoints[0].Request
	require.Len(t, fields, 1)
	assert.Equal(t, "items", fields[0].Values.Name)
	assert.Equal(t, "field 'items': unknown type 'Other'", fields[0].Error)
}

func scalarType(name string) typeconv.FieldType { return typeconv.FieldType{Name: name} }

// Поле под черновиком endpoint — черновик, пока endpoint не станет настоящим (FAQ 8);
// затем записывается вместе с ним.
func TestFieldUnderEndpointDraft(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)

	epId := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get", Path: "/:id"})
	require.NoError(t, err)

	fieldId := uuid.New()
	title := models.FieldValues{Part: models.PartRequest, Name: "title", Type: scalarType("string"), Source: "body"}
	f, err := rep.PutField(epId, fieldId, title)
	require.NoError(t, err)
	assert.Nil(t, f, "под черновиком endpoint поле — черновик, даже готовое")
	f, err = rep.PutField(epId, fieldId, title)
	require.NoError(t, err, "повтор даёт то же состояние")
	assert.Nil(t, f)

	respId := uuid.New()
	_, err = rep.PutField(epId, respId, models.FieldValues{Part: models.PartResponse, Name: "items"})
	require.NoError(t, err, "без типа — тоже черновик")

	ep := mustTree(t, rep).Services[0].Controllers[0].Endpoints[0]
	assert.True(t, ep.Draft)
	assert.Equal(t, []*FieldNode{{fieldId, title, true, []string{}, "", false}}, ep.Request)
	assert.Equal(t, []*FieldNode{{respId, models.FieldValues{Part: models.PartResponse, Name: "items"}, true, []string{"type"}, "", false}}, ep.Response)
	assert.NotNil(t, rep.FieldDraft(fieldId), "черновик пережил сборку дерева")

	// проверки на входе — как у настоящего endpoint
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartRequest, Name: "id", Type: scalarType("string"), Source: "query"})
	assertHTTPStatus(t, err, http.StatusConflict)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartRequest, Name: "title", Source: "query"})
	assertHTTPStatus(t, err, http.StatusConflict)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartResponse, Name: "title"})
	require.NoError(t, err, "имя занято только в своей части")
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartRequest, Name: "x", Source: "path"})
	assertHTTPStatus(t, err, http.StatusBadRequest)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartRequest, Name: "x", Source: "cookie"})
	assertHTTPStatus(t, err, http.StatusBadRequest)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartRequest, Name: "x", Type: scalarType("other")})
	assertHTTPStatus(t, err, http.StatusBadRequest)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartDto, Name: "x"})
	assertHTTPStatus(t, err, http.StatusBadRequest)

	e, err := rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"})
	require.NoError(t, err)
	require.NotNil(t, e)
	require.NoError(t, svc.Flush())

	got, err := rep.Field(fieldId)
	require.NoError(t, err, "готовое поле стало настоящим")
	assert.Equal(t, "title", got.Name())
	assert.Nil(t, rep.FieldDraft(fieldId))
	assert.Regexp(t, "Title +string +`json:\"title\"`", readText(t, filepath.Join(dir, "shop/backend/request/item.go")))
	assert.NotNil(t, rep.FieldDraft(respId), "неготовое осталось черновиком")

	ep = mustTree(t, rep).Services[0].Controllers[0].Endpoints[0]
	assert.False(t, ep.Draft)
	require.Len(t, ep.Request, 2)
	assert.Equal(t, "id", ep.Request[0].Values.Name)
	assert.Equal(t, fieldId, ep.Request[1].Id)
	assert.False(t, ep.Request[1].Draft)

	// повтор того же PutEndpoint ничего не меняет
	_, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"})
	require.NoError(t, err)
	assert.Len(t, mustTree(t, rep).Services[0].Controllers[0].Endpoints[0].Request, 2)
}

// Поле, конфликтующее с новым endpoint, остаётся черновиком (решение планировщика 2).
func TestConflictingFieldStaysDraft(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)

	epId := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get"})
	require.NoError(t, err)
	fieldId := uuid.New()
	_, err = rep.PutField(epId, fieldId, models.FieldValues{Part: models.PartRequest, Name: "id", Type: scalarType("string"), Source: "query"})
	require.NoError(t, err)

	// path изменился так, что имя поля стало параметром
	e, err := rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"})
	require.NoError(t, err, "endpoint создаётся несмотря на поле")
	require.NotNil(t, e)
	require.NoError(t, svc.Flush())
	assert.NotNil(t, rep.FieldDraft(fieldId))

	_, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "id", Type: scalarType("string"), Source: "query"})
	assertHTTPStatus(t, err, http.StatusConflict)
	f, err := rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "query_id", Type: scalarType("string"), Source: "query"})
	require.NoError(t, err)
	assert.NotNil(t, f, "исправленное поле создаётся у настоящего endpoint")
}

// У сервиса go полей нет (FAQ 13).
func TestFieldUnderGoEndpointDraft(t *testing.T) {
	dir := t.TempDir()
	rep := New(templateSet(t, "go", dir))
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	ctl, err := models.NewController(svc, uuid.New(), "item")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	mustTree(t, rep)

	epId := uuid.New()
	_, err = rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get"})
	require.NoError(t, err)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartRequest, Name: "title"})
	assertHTTPStatus(t, err, http.StatusBadRequest)
}
