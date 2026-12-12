package controller_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/controller"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker/template"
)

// newMakerAPI — API над временной папкой с сервисами по шаблону maker.
func newMakerAPI(t *testing.T, dir string) *api {
	tpl, err := template.New(os.DirFS("../../templates"), "maker")
	require.NoError(t, err)
	mak, err := maker.New(tpl, dir)
	require.NoError(t, err)

	server := echo.New()
	controller.New(server, models.TemplateSet{Name: "maker", Template: tpl, Node: mak, SrcDir: dir})

	return &api{t, server}
}

// DTO-тип и поле request дописываются в Go- и TS-файлы контроллера.
func TestDtoAndField(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "maker"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "create", "method": "POST"})

	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"draft": true, "id": dtoId, "name": "tag"})
	a.ok("POST", "/api/field/parent/"+dtoId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "dto", "name": "label", "type": "string"})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true,
		"id": uuid.New().String(), "part": "request", "name": "tags", "type": "tag", "array": true, "source": "body",
	})
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true,
		"id": uuid.New().String(), "part": "response", "name": "created_at", "type": "datetime", "optional": true,
	})

	reqGo := readFile(t, filepath.Join(dir, "shop/backend/request/item.go"))
	assert.Contains(t, reqGo, "type ItemCreate struct {\n\tTags []ItemTag `json:\"tags\"`\n}")
	assert.Contains(t, reqGo, "// dto\ntype ItemTag struct {\n\tLabel string `json:\"label\"`\n}")

	respGo := readFile(t, filepath.Join(dir, "shop/backend/response/item.go"))
	assert.Contains(t, respGo, "CreatedAt *time.Time `json:\"created_at\"`")

	reqTs := readFile(t, filepath.Join(dir, "shop/frontend/src/api/request/item.ts"))
	assert.Contains(t, reqTs, "export type ItemCreate = {\n  tags: ItemTag[]\n}")
	assert.Contains(t, reqTs, "export type ItemTag = {\n  label: string\n}")

	respTs := readFile(t, filepath.Join(dir, "shop/frontend/src/api/response/item.ts"))
	assert.Contains(t, respTs, "created_at: Time | null")

	// неверный формат и занятое имя
	code, _ := a.do("POST", "/api/field/parent/"+epId, map[string]any{"id": uuid.New().String(), "part": "request", "name": "Bad", "type": "string", "source": "body"})
	assert.Equal(t, http.StatusBadRequest, code)
	code, _ = a.do("POST", "/api/dto/controller/"+ctlId, map[string]any{"id": uuid.New().String(), "name": "create"})
	assert.Equal(t, http.StatusBadRequest, code)
}

// Черновик поля не пишется на диск; изменение и удаление поля и DTO-типа.
func TestDtoAndFieldChanges(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "maker"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "create", "method": "POST"})
	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"draft": true, "id": dtoId, "name": "tag"})
	reqGo := filepath.Join(dir, "shop/backend/request/item.go")

	fieldId := uuid.New().String()
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": fieldId, "part": "request", "name": "tags"})
	assert.Contains(t, readFile(t, reqGo), "type ItemCreate struct {\n}", "черновик не на диске")

	a.ok("PUT", "/api/field/"+fieldId, map[string]any{"name": "tags", "type": "tag", "array": true, "source": "body"})
	assert.Contains(t, readFile(t, reqGo), "Tags []ItemTag `json:\"tags\"`")

	out := a.ok("DELETE", "/api/dto/"+dtoId, nil)
	assert.NotNil(t, out["linked"], "DTO-тип используется полем: без выбора — список, ничего не удалено")
	assert.Contains(t, readFile(t, reqGo), "Tags []ItemTag `json:\"tags\"`")

	a.ok("PUT", "/api/dto/"+dtoId, map[string]any{"name": "label"})
	assert.Contains(t, readFile(t, reqGo), "Tags []ItemLabel `json:\"tags\"`")

	a.ok("DELETE", "/api/field/"+fieldId, nil)
	a.ok("DELETE", "/api/dto/"+dtoId, nil)
	assert.NotContains(t, readFile(t, reqGo), "ItemLabel")

	draftId := uuid.New().String()
	a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": draftId, "part": "response", "name": "total"})
	a.ok("DELETE", "/api/field/"+draftId, nil)
	code, _ := a.do("PUT", "/api/field/"+draftId, map[string]any{"name": "total", "type": "int"})
	assert.Equal(t, http.StatusNotFound, code, "черновик удалён")
}

// Поля под черновиком DTO без имени ссылаются на него по uuid; запись DTO переводит ссылки
// всех полей, а не первого (settle_api.go, writeDto).
func TestDraftDtoReferencedByAllFields(t *testing.T) {
	dir := t.TempDir()
	a := newMakerAPI(t, dir)

	serviceId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": serviceId, "name": "shop", "template": "maker"})
	ctlId := uuid.New().String()
	a.ok("POST", "/api/controller/service/"+serviceId, map[string]any{"id": ctlId, "name": "item"})
	epId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"draft": true, "id": epId, "name": "create", "method": "POST"})
	dtoId := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"draft": true, "id": dtoId, "name": ""})
	for _, name := range []string{"tags", "others"} {
		a.ok("POST", "/api/field/parent/"+epId, map[string]any{"draft": true, "id": uuid.New().String(), "part": "request", "name": name, "type": dtoId, "array": true, "source": "body"})
	}

	a.ok("PUT", "/api/dto/"+dtoId, map[string]any{"name": "tag"})

	src := readFile(t, filepath.Join(dir, "shop/backend/request/item.go"))
	assert.Contains(t, src, "[]ItemTag `json:\"tags\"`")
	assert.Contains(t, src, "[]ItemTag `json:\"others\"`")
}
