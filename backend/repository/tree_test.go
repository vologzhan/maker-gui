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
	entity, err := models.NewEntity(svc, uuid.New(), "product", nil, nil, uuid.New(), models.NewPkValues())
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	modelPath := filepath.Join(dir, "shop/entity/product.go")

	mustTree(t, rep) // регистрирует модели

	id := uuid.New()
	errs, err := rep.PutAttribute(entity.Id(), id, models.AttributeValues{NameDb: "title"}, PutDraft)
	require.NoError(t, err)
	assert.Equal(t, models.FieldErrors{{Name: "type", Message: "required"}}, errs, "без type_db — черновик")

	attrs := mustTree(t, rep).Services[0].Entities[0].Attributes
	require.Len(t, attrs, 2, "колонка id создаётся с таблицей")
	assert.Equal(t, &AttributeNode{Id: id, Values: models.AttributeValues{NameDb: "title"}, Draft: true, Errors: models.FieldErrors{{Name: "type", Message: "required"}}}, attrs[1])
	assert.NotContains(t, readText(t, modelPath), "Title")

	// изменение черновика без type_db: последние значения запомнены
	_, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "title", Nullable: true}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, models.AttributeValues{NameDb: "title", Nullable: true}, rep.AttributeDraft(id).Values)
	assert.Equal(t, entity.Id(), rep.AttributeDraft(id).ParentId)

	errs, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "title", Type: typeconv.ColumnType{Name: "text"}}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)

	assert.Contains(t, readText(t, modelPath), "Title")
	attrs = mustTree(t, rep).Services[0].Entities[0].Attributes
	require.Len(t, attrs, 2)
	assert.Equal(t, id, attrs[1].Id, "тот же id")
	assert.False(t, attrs[1].Draft)
	assert.Empty(t, attrs[1].Errors)
	assert.Equal(t, "text", attrs[1].Values.Type.Name)
	assert.Nil(t, rep.AttributeDraft(id), "черновик снят")

	// очищенный type_db у записанной колонки — черновик поверх неё, файл не меняется (FAQ 2)
	errs, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "title"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, models.FieldErrors{{Name: "type", Message: "required"}}, errs)
	assert.Contains(t, readText(t, modelPath), "Title")
	_, err = rep.PutAttribute(uuid.Nil, id, models.AttributeValues{NameDb: "name", Type: typeconv.ColumnType{Name: "text"}}, PutUpdate)
	require.NoError(t, err)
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
	ctl, err := models.NewController(svc, uuid.New(), "item", "")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	mustTree(t, rep)
	return dir, rep, svc, ctl
}

func TestEndpointAndFieldDrafts(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)

	epId := uuid.New()
	errs, err := rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get", Path: "/:id"}, PutDraft)
	require.NoError(t, err)
	assert.Equal(t, []string{"method"}, errorNames(errs))

	eps := mustTree(t, rep).Services[0].Controllers[0].Endpoints
	require.Len(t, eps, 1)
	assert.Equal(t, &EndpointNode{Node[models.EndpointValues]{epId, models.EndpointValues{Name: "get", Path: "/:id"}, true, models.FieldErrors{{Name: "method", Message: "required"}}}, "/api/item/:id", []*FieldNode{}, []*FieldNode{}}, eps[0])

	errs, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Nil(t, rep.EndpointDraft(epId))
	e, err := rep.Endpoint(epId)
	require.NoError(t, err)

	// path-поле зарегистрировано
	req, err := e.Request()
	require.NoError(t, err)
	got, err := rep.Field(req[0].Id())
	require.NoError(t, err)
	assert.Same(t, req[0], got)

	fieldId := uuid.New()
	errs, err = rep.PutField(epId, fieldId, models.FieldValues{Part: models.PartRequest, Name: "title", Type: scalarType("string")}, PutDraft)
	require.NoError(t, err)
	assert.Equal(t, []string{"source"}, errorNames(errs), "без source — черновик")
	assert.Equal(t, models.PartRequest, rep.FieldDraft(fieldId).Values.Part)

	propId := uuid.New()
	_, err = rep.PutField(uuid.Nil, propId, models.FieldValues{}, PutUpdate)
	assertHTTPStatus(t, err, http.StatusNotFound)

	// изменение: часть берётся из черновика
	errs, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "title", Type: scalarType("string"), Source: "body"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	requestFile := filepath.Join(dir, "shop/backend/request/item.go")
	assert.Regexp(t, "Title +string +`json:\"title\"`", readText(t, requestFile))

	// очищенное обязательное поле записанного узла — черновик поверх него, файл не меняется
	errs, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "title", Source: "body"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"type"}, errorNames(errs))
	assert.Regexp(t, "Title +string", readText(t, requestFile))

	// смена path: path-поле id удалено, item_id зарегистрировано
	_, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:item_id"}, PutUpdate)
	require.NoError(t, err)
	_, err = rep.Field(req[0].Id())
	assert.Error(t, err, "удалённое path-поле забыто")

	assert.True(t, rep.DeleteDraft(fieldId))
	assert.False(t, rep.DeleteDraft(fieldId))
}

func TestOrphanDraftsDropped(t *testing.T) {
	_, rep, _, ctl := makerShop(t)

	draftId := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), draftId, models.EndpointValues{Name: "get"}, PutDraft)
	require.NoError(t, err)

	require.NoError(t, rep.Reload())
	ctls := mustTree(t, rep).Services[0].Controllers
	require.Len(t, ctls, 1)
	require.Len(t, ctls[0].Endpoints, 1, "черновик переезжает на новый id контроллера (FAQ 8)")
	assert.Equal(t, draftId, ctls[0].Endpoints[0].Id)

	written, err := rep.Controller(ctls[0].Id)
	require.NoError(t, err)
	require.NoError(t, written.Delete())
	rep.DeleteController(written)
	mustTree(t, rep)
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
			_, err := models.NewEntity(svc, uuid.New(), entity, nil, nil, uuid.New(), models.NewPkValues())
			require.NoError(t, err)
		}
		require.NoError(t, svc.Flush())
	}

	tree := mustTree(t, rep)
	assert.Equal(t, []string{"go"}, tree.Templates, "фиксированный набор не предлагается")

	var names []string
	for _, s := range tree.Services {
		names = append(names, s.Values.Name+"/"+s.Values.Template)
	}
	assert.Equal(t, []string{"alpha-shop/go", "self/maker", "zoo/go"}, names)
	assert.True(t, tree.Services[1].Fixed)
	assert.Equal(t, "order", tree.Services[0].Entities[0].Values.Name)
	assert.Equal(t, "user", tree.Services[0].Entities[1].Values.Name)
}

func TestFieldWithUnknownType(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	_, err := rep.PutEndpoint(ctl.Id(), uuid.New(), models.EndpointValues{Name: "list", Method: "GET"}, PutStrict)
	require.NoError(t, err)

	reqPath := filepath.Join(dir, "shop/backend/request/item.go")
	require.NoError(t, os.WriteFile(reqPath, []byte("package request\n\ntype ItemList struct {\n\tItems []Other `json:\"items\"`\n}\n"), 0o644))
	require.NoError(t, rep.Reload())

	fields := mustTree(t, rep).Services[0].Controllers[0].Endpoints[0].Request
	require.Len(t, fields, 1)
	assert.Equal(t, "items", fields[0].Values.Name)
	assert.Equal(t, models.FieldErrors{{Name: "type", Message: "field 'items': unknown type 'Other'"}}, fields[0].Errors)
}

func scalarType(name string) typeconv.FieldType { return typeconv.FieldType{Name: name} }

// Поле под черновиком endpoint — черновик, даже готовое (FAQ 7); проверки — те же, что у поля
// записанного endpoint; запись endpoint каскадом пишет готовые поля.
func TestFieldUnderEndpointDraft(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)

	epId := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get", Path: "/:id"}, PutDraft)
	require.NoError(t, err)

	fieldId := uuid.New()
	title := models.FieldValues{Part: models.PartRequest, Name: "title", Type: scalarType("string"), Source: "body"}
	errs, err := rep.PutField(epId, fieldId, title, PutDraft)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.NotNil(t, rep.FieldDraft(fieldId), "под черновиком endpoint поле — черновик, даже готовое")

	respId := uuid.New()
	_, err = rep.PutField(epId, respId, models.FieldValues{Part: models.PartResponse, Name: "items"}, PutDraft)
	require.NoError(t, err, "без типа — тоже черновик")

	ep := mustTree(t, rep).Services[0].Controllers[0].Endpoints[0]
	assert.True(t, ep.Draft)
	assert.Equal(t, []*FieldNode{{fieldId, title, true, models.FieldErrors{}}}, ep.Request)
	assert.Equal(t, []*FieldNode{{respId, models.FieldValues{Part: models.PartResponse, Name: "items"}, true, models.FieldErrors{{Name: "type", Message: "required"}}}}, ep.Response)

	// проверки — ошибки полей; часть не того родителя — 400
	for _, tc := range []struct {
		v    models.FieldValues
		name string
	}{
		{models.FieldValues{Part: models.PartRequest, Name: "id", Type: scalarType("string"), Source: "query"}, "name"},
		{models.FieldValues{Part: models.PartRequest, Name: "title", Type: scalarType("string"), Source: "query"}, "name"},
		{models.FieldValues{Part: models.PartRequest, Name: "x", Type: scalarType("string"), Source: "cookie"}, "source"},
		{models.FieldValues{Part: models.PartRequest, Name: "x", Type: scalarType("other"), Source: "query"}, "type"},
	} {
		id := uuid.New()
		errs, err := rep.PutField(epId, id, tc.v, PutDraft)
		require.NoError(t, err)
		assert.Contains(t, errorNames(errs), tc.name, "%v", tc.v)
		rep.DeleteDraft(id)
	}
	otherId := uuid.New()
	errs, err = rep.PutField(epId, otherId, models.FieldValues{Part: models.PartResponse, Name: "title", Type: scalarType("string")}, PutDraft)
	require.NoError(t, err)
	assert.Empty(t, errs, "имя занято только в своей части")
	rep.DeleteDraft(otherId)
	_, err = rep.PutField(epId, uuid.New(), models.FieldValues{Part: models.PartDto, Name: "x"}, PutDraft)
	assertHTTPStatus(t, err, http.StatusBadRequest)

	_, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"}, PutUpdate)
	require.NoError(t, err)

	got, err := rep.Field(fieldId)
	require.NoError(t, err, "готовое поле записано каскадом")
	assert.Equal(t, "title", got.Name())
	assert.Nil(t, rep.FieldDraft(fieldId))
	assert.Regexp(t, "Title +string +`json:\"title\"`", readText(t, filepath.Join(dir, "shop/backend/request/item.go")))
	assert.NotNil(t, rep.FieldDraft(respId), "неготовое осталось черновиком")

	// повтор того же PutEndpoint ничего не меняет
	_, err = rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"}, PutUpdate)
	require.NoError(t, err)
	ep = mustTree(t, rep).Services[0].Controllers[0].Endpoints[0]
	assert.False(t, ep.Draft)
	assert.Equal(t, "id", ep.Request[0].Values.Name)
	assert.Equal(t, fieldId, ep.Request[1].Id)
	assert.False(t, ep.Request[1].Draft)
}

// Поле, конфликтующее с путём нового endpoint, остаётся черновиком с ошибкой имени, endpoint
// записывается (решение планировщика 2); исправленное имя записывает поле.
func TestConflictingFieldStaysDraft(t *testing.T) {
	_, rep, _, ctl := makerShop(t)

	epId := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), epId, models.EndpointValues{Name: "get"}, PutDraft)
	require.NoError(t, err)
	fieldId := uuid.New()
	_, err = rep.PutField(epId, fieldId, models.FieldValues{Part: models.PartRequest, Name: "id", Type: scalarType("string"), Source: "query"}, PutDraft)
	require.NoError(t, err)

	errs, err := rep.PutEndpoint(uuid.Nil, epId, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs, "endpoint записан несмотря на поле")
	assert.NotNil(t, rep.FieldDraft(fieldId))

	errs, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "id", Type: scalarType("string"), Source: "query"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs))
	errs, err = rep.PutField(uuid.Nil, fieldId, models.FieldValues{Name: "query_id", Type: scalarType("string"), Source: "query"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	_, err = rep.Field(fieldId)
	assert.NoError(t, err, "исправленное поле записано у endpoint")
}
