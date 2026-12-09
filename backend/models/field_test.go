package models_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
	"github.com/vologzhan/maker/template"
)

func newMakerRoot(t *testing.T, dir string) *models.Root {
	t.Helper()
	tpl, err := template.New(os.DirFS("../../templates"), "maker")
	require.NoError(t, err)
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	return models.NewRoot(models.TemplateSet{Name: "maker", Template: tpl, Node: node, SrcDir: dir})
}

// shop — сервис maker во временной папке с контроллером item.
func newShop(t *testing.T) (dir string, svc *models.Service, ctl *models.Controller) {
	t.Helper()
	dir = t.TempDir()
	svc, err := models.NewService(newMakerRoot(t, dir), uuid.New(), "shop")
	require.NoError(t, err)
	ctl, err = models.NewController(svc, uuid.New(), "item")
	require.NoError(t, err)
	return dir, svc, ctl
}

type fieldView struct {
	Name   string
	Type   typeconv.FieldType
	Source string
}

func view(t *testing.T, list func() ([]*models.Field, error)) []fieldView {
	t.Helper()
	fields, err := list()
	require.NoError(t, err)
	out := []fieldView{}
	for _, f := range fields {
		typ, err := f.Type()
		require.NoError(t, err)
		out = append(out, fieldView{f.Name(), typ, f.Source()})
	}
	return out
}

func assertStatus(t *testing.T, err error, status int) {
	t.Helper()
	var coded interface{ StatusCode() int }
	require.True(t, errors.As(err, &coded), "error with status expected, got %v", err)
	assert.Equal(t, status, coded.StatusCode(), err.Error())
}

func scalar(name string) typeconv.FieldType { return typeconv.FieldType{Name: name} }

func TestEndpointPathFields(t *testing.T) {
	dir, svc, ctl := newShop(t)

	ep, err := models.NewEndpoint(ctl, uuid.New(), "get", "GET", "/:id")
	require.NoError(t, err)
	assert.Equal(t, []fieldView{{"id", scalar("uuid"), "path"}}, view(t, ep.Request))
	require.NoError(t, svc.Flush())
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/request/item.go")),
		"type ItemGet struct {\n\tId uuid.UUID `param:\"id\"`\n}")

	// тип path-поля можно менять, он сохраняется при смене path
	req, _ := ep.Request()
	require.NoError(t, req[0].Update("id", scalar("int"), "path"))
	require.NoError(t, ep.Update("get", "GET", "/:id/x/:item_id"))
	assert.Equal(t, []fieldView{{"id", scalar("int"), "path"}, {"item_id", scalar("uuid"), "path"}}, view(t, ep.Request))

	require.NoError(t, ep.Update("get", "GET", "/:item_id/x"))
	assert.Equal(t, []fieldView{{"item_id", scalar("uuid"), "path"}}, view(t, ep.Request))
	require.NoError(t, svc.Flush())

	reqGo := read(t, filepath.Join(dir, "shop/backend/request/item.go"))
	assert.Contains(t, reqGo, "type ItemGet struct {\n\tItemId uuid.UUID `param:\"item_id\"`\n}")
	assert.Contains(t, read(t, filepath.Join(dir, "shop/frontend/src/api/request/item.ts")),
		"export type ItemGet = {\n  item_id: Uuid\n}")
}

func TestPathFieldsCannotBeEditedDirectly(t *testing.T) {
	_, _, ctl := newShop(t)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "get", "GET", "/:id")
	require.NoError(t, err)
	req, _ := ep.Request()
	id := req[0]

	_, err = models.NewEndpointField(ep, models.PartRequest, uuid.New(), "other", scalar("uuid"), "path")
	assertStatus(t, err, http.StatusBadRequest)
	assertStatus(t, id.Update("renamed", scalar("uuid"), "path"), http.StatusBadRequest)
	assertStatus(t, id.Update("id", scalar("uuid"), "body"), http.StatusBadRequest)
	assertStatus(t, id.Delete(), http.StatusBadRequest)

	body, err := models.NewEndpointField(ep, models.PartRequest, uuid.New(), "title", scalar("string"), "body")
	require.NoError(t, err)
	assertStatus(t, body.Update("title", scalar("string"), "path"), http.StatusBadRequest)

	_, err = models.NewEndpointField(ep, models.PartRequest, uuid.New(), "title", scalar("int"), "query")
	assertStatus(t, err, http.StatusConflict)
}

func TestDtoRenameUpdatesReferences(t *testing.T) {
	dir, svc, ctl := newShop(t)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "list", "GET", "")
	require.NoError(t, err)

	tag, err := models.NewDto(ctl, uuid.New(), "tag")
	require.NoError(t, err)
	_, err = models.NewDtoField(tag, uuid.New(), "label", scalar("string"))
	require.NoError(t, err)
	tagType := typeconv.FieldType{Name: "tag", Array: true}
	_, err = models.NewEndpointField(ep, models.PartResponse, uuid.New(), "tags", tagType, "")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/response/item.go")), "Tags []ItemTag `json:\"tags\"`")

	require.NoError(t, tag.Update("label"))
	require.NoError(t, svc.Flush())

	labelType := typeconv.FieldType{Name: "label", Array: true}
	assert.Equal(t, []fieldView{{"tags", labelType, ""}}, view(t, ep.Response))
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/response/item.go")), "Tags []ItemLabel `json:\"tags\"`")
	assert.Contains(t, read(t, filepath.Join(dir, "shop/frontend/src/api/response/item.ts")), "  tags: ItemLabel[]\n")

	// переименование контроллера тоже меняет имя Go-типа
	require.NoError(t, ctl.Update("product", "/api/item"))
	require.NoError(t, svc.Flush())
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/response/product.go")), "Tags []ProductLabel `json:\"tags\"`")
	assert.Equal(t, []fieldView{{"tags", labelType, ""}}, view(t, ep.Response))

	// перечитанный сервис распознаёт ссылку на DTO-тип
	reread := newMakerRoot(t, dir)
	services, err := reread.Services()
	require.NoError(t, err)
	ctls, err := services[0].Controllers()
	require.NoError(t, err)
	eps, err := ctls[0].Endpoints()
	require.NoError(t, err)
	assert.Equal(t, []fieldView{{"tags", labelType, ""}}, view(t, eps[0].Response))
	resp, err := eps[0].Response()
	require.NoError(t, err)
	assert.Equal(t, models.PartResponse, resp[0].Part())
	assert.Equal(t, eps[0].Id(), resp[0].ParentId())
	dtos, err := ctls[0].Dtos()
	require.NoError(t, err)
	require.Len(t, dtos, 1)
	assert.Equal(t, "label", dtos[0].Name())
	assert.Equal(t, []fieldView{{"label", scalar("string"), ""}}, view(t, dtos[0].Fields))
	props, err := dtos[0].Fields()
	require.NoError(t, err)
	assert.Equal(t, models.PartDto, props[0].Part())
	assert.Equal(t, dtos[0].Id(), props[0].ParentId())

	// переименовать DTO-тип в имя endpoint или в скаляр нельзя
	assertStatus(t, tag.Update("list"), http.StatusConflict)
	assertStatus(t, tag.Update("int"), http.StatusBadRequest)

	// удалить DTO-тип, на который ссылаются, нельзя
	label := tag
	assertStatus(t, label.Delete(), http.StatusConflict)
}

func TestDtoNameUnique(t *testing.T) {
	_, _, ctl := newShop(t)
	_, err := models.NewEndpoint(ctl, uuid.New(), "list", "GET", "")
	require.NoError(t, err)
	_, err = models.NewDto(ctl, uuid.New(), "tag")
	require.NoError(t, err)

	_, err = models.NewDto(ctl, uuid.New(), "list")
	assertStatus(t, err, http.StatusConflict)
	_, err = models.NewDto(ctl, uuid.New(), "tag")
	assertStatus(t, err, http.StatusConflict)
	_, err = models.NewEndpoint(ctl, uuid.New(), "tag", "GET", "/tag")
	assertStatus(t, err, http.StatusConflict)
	_, err = models.NewDto(ctl, uuid.New(), "uuid")
	assertStatus(t, err, http.StatusBadRequest)
}

func TestFieldUnknownTypeOnRead(t *testing.T) {
	dir, svc, ctl := newShop(t)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "list", "GET", "")
	require.NoError(t, err)
	_, err = models.NewEndpointField(ep, models.PartResponse, uuid.New(), "items", scalar("string"), "")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())

	respPath := filepath.Join(dir, "shop/backend/response/item.go")
	require.NoError(t, os.WriteFile(respPath, []byte("package response\n\n"+
		"type ItemList struct {\n\tItems []Controller `json:\"items\"`\n}\n"), 0o644))

	services, err := newMakerRoot(t, dir).Services()
	require.NoError(t, err)
	ctls, err := services[0].Controllers()
	require.NoError(t, err)
	eps, err := ctls[0].Endpoints()
	require.NoError(t, err)
	resp, err := eps[0].Response()
	require.NoError(t, err)
	require.Len(t, resp, 1)
	_, err = resp[0].Type()
	assert.EqualError(t, err, "field 'items': unknown type 'Controller'")
}

func TestDtoDelete(t *testing.T) {
	dir, svc, ctl := newShop(t)
	node, err := models.NewDto(ctl, uuid.New(), "node")
	require.NoError(t, err)
	// ссылка из собственного поля не мешает удалению
	_, err = models.NewDtoField(node, uuid.New(), "children", typeconv.FieldType{Name: "node", Array: true})
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/request/item.go")), "Children []ItemNode `json:\"children\"`")

	require.NoError(t, node.Delete())
	require.NoError(t, svc.Flush())
	assert.NotContains(t, read(t, filepath.Join(dir, "shop/backend/request/item.go")), "ItemNode")
	dtos, err := ctl.Dtos()
	require.NoError(t, err)
	assert.Empty(t, dtos)

	_, err = models.NewDtoField(node, uuid.New(), "x", scalar("missing"))
	assertStatus(t, err, http.StatusBadRequest)
}

func TestFieldTypeMustExist(t *testing.T) {
	_, _, ctl := newShop(t)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "list", "GET", "")
	require.NoError(t, err)

	_, err = models.NewEndpointField(ep, models.PartResponse, uuid.New(), "x", scalar("tag"), "")
	assertStatus(t, err, http.StatusBadRequest)
	_, err = models.NewEndpointField(ep, models.PartRequest, uuid.New(), "x", scalar("string"), "header")
	assertStatus(t, err, http.StatusBadRequest)
}

func TestBodyFieldBecomesPathField(t *testing.T) {
	_, _, ctl := newShop(t)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "get", "GET", "")
	require.NoError(t, err)
	_, err = models.NewEndpointField(ep, models.PartRequest, uuid.New(), "code", scalar("string"), "query")
	require.NoError(t, err)

	require.NoError(t, ep.Update("get", "GET", "/:code"))
	assert.Equal(t, []fieldView{{"code", scalar("string"), "path"}}, view(t, ep.Request))
}

func TestGoTemplateHasNoFields(t *testing.T) {
	dir := t.TempDir()
	tpl, err := template.New(os.DirFS("../../templates"), "go")
	require.NoError(t, err)
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	root := models.NewRoot(models.TemplateSet{Name: "go", Template: tpl, Node: node, SrcDir: dir})

	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	assert.False(t, svc.HasFields())
	ctl, err := models.NewController(svc, uuid.New(), "item")
	require.NoError(t, err)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "get", "GET", "/:id")
	require.NoError(t, err)
	assert.Empty(t, view(t, ep.Request), "path-поля не создаются без полей в шаблоне")

	_, err = models.NewEndpointField(ep, models.PartResponse, uuid.New(), "x", scalar("string"), "")
	assertStatus(t, err, http.StatusBadRequest)
	_, err = models.NewDto(ctl, uuid.New(), "tag")
	assertStatus(t, err, http.StatusBadRequest)

	_, makerSvc, _ := newShop(t)
	assert.True(t, makerSvc.HasFields())
}
