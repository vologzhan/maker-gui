package repository

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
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

func mustTree(t *testing.T, rep *Repositories) *Tree {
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
	entity, err := models.NewEntity(svc, uuid.New(), "product", uuid.New(), models.NewPkValues())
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
func makerShop(t *testing.T) (string, *Repositories, *models.Service, *models.Controller) {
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
			_, err := models.NewEntity(svc, uuid.New(), entity, uuid.New(), models.NewPkValues())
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

func scalarType(name string) typeconv.FieldType { return typeconv.FieldType{Name: name} }
