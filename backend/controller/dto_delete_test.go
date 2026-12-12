package controller_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dtoTagAPI — сервис shop: endpoint create с полем request tags типа DTO tag (поле label).
func dtoTagAPI(t *testing.T, dir string) (*api, map[string]string) {
	a := newMakerAPI(t, dir)
	ids := map[string]string{
		"service": uuid.New().String(), "controller": uuid.New().String(),
		"endpoint": uuid.New().String(), "tag": uuid.New().String(),
	}
	a.ok("POST", "/api/service", map[string]any{"id": ids["service"], "name": "shop", "template": "maker"})
	a.ok("POST", "/api/controller/service/"+ids["service"], map[string]any{"id": ids["controller"], "name": "item"})
	a.ok("POST", "/api/endpoint/controller/"+ids["controller"], map[string]any{"draft": true, "id": ids["endpoint"], "name": "create", "method": "POST"})
	a.ok("POST", "/api/dto/controller/"+ids["controller"], map[string]any{"draft": true, "id": ids["tag"], "name": "tag"})
	a.ok("POST", "/api/field/parent/"+ids["tag"], map[string]any{"draft": true, "id": uuid.New().String(), "part": "dto", "name": "label", "type": "string"})
	a.ok("POST", "/api/field/parent/"+ids["endpoint"], map[string]any{"draft": true, "id": uuid.New().String(), "part": "request", "name": "tags", "type": "tag", "array": true, "source": "body"})

	return a, ids
}

// Удаление DTO, которым типизировано поле (TASK п. 4, №7, №20): без выбора — список и ничего не
// записано; Unlink — поле становится string, в дереве — ошибка типа до перечитывания.
func TestDtoDeleteUnlinksField(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)
	reqPath := filepath.Join(dir, "shop/backend/request/item.go")
	before := readFile(t, reqPath)

	out := a.ok("DELETE", "/api/dto/"+ids["tag"], map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Len(t, rows, 1)
	assert.Equal(t, "unlink", rows["create / request / tags"]["default"])
	assert.Equal(t, []any{"unlink", "delete"}, rows["create / request / tags"]["actions"])
	assert.Equal(t, before, readFile(t, reqPath))

	out = a.ok("DELETE", "/api/dto/"+ids["tag"], nil)
	assert.Len(t, linkedRows(t, out), 1, "без выбора — снова список")
	assert.Equal(t, before, readFile(t, reqPath))

	code, out := deleteLinked(a, "/api/dto/"+ids["tag"], map[string]string{"create / request / tags": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	src := readFile(t, reqPath)
	assert.Contains(t, src, "Tags []string `json:\"tags\"`")
	assert.NotContains(t, src, "ItemTag")
	assert.Equal(t, []string{"type: required"}, errorsOf(requestField(a, "item", "create", "tags")))

	fresh := newMakerAPI(t, dir)
	assert.Empty(t, errorsOf(requestField(fresh, "item", "create", "tags")))
}

// requestField — поле request endpoint epName контроллера ctlName в дереве (по именам: после
// перечитывания id другие).
func requestField(a *api, ctlName, epName, name string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, c := range list(s["controllers"]) {
			if c["name"] != ctlName {
				continue
			}
			for _, e := range list(c["endpoints"]) {
				if e["name"] != epName {
					continue
				}
				for _, f := range list(e["request"]) {
					if f["name"] == name {
						return f
					}
				}
			}
		}
	}
	a.t.Fatalf("field %s not found in tree", name)
	return nil
}

// Delete — поле удаляется вместе с ссылкой; после перечитывания в DTO-типе и endpoint его нет.
func TestDtoDeleteRemovesField(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)

	code, out := deleteLinked(a, "/api/dto/"+ids["tag"], map[string]string{"create / request / tags": "delete"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	src := readFile(t, filepath.Join(dir, "shop/backend/request/item.go"))
	assert.NotContains(t, src, "Tags")
	assert.NotContains(t, src, "ItemTag")
}

// Path-поле request следует за path endpoint: у него только Unlink, Delete не сработает (Р5).
func TestDtoDeletePathFieldOnlyUnlinks(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)
	getId := uuid.New().String()
	a.ok("POST", "/api/endpoint/controller/"+ids["controller"], map[string]any{"draft": true, "id": getId, "name": "get", "method": "GET", "path": "/:code"})
	codeField := requestField(a, "item", "get", "code")
	a.ok("PUT", "/api/field/"+codeField["id"].(string), map[string]any{"name": "code", "type": "tag", "source": "path"})

	out := a.ok("DELETE", "/api/dto/"+ids["tag"], map[string]any{"preview": true})
	rows := linkedRows(t, out)
	require.Contains(t, rows, "get / request / code")
	assert.Equal(t, []any{"unlink"}, rows["get / request / code"]["actions"])

	code, out := deleteLinked(a, "/api/dto/"+ids["tag"], map[string]string{"get / request / code": "delete"})
	assert.Equal(t, http.StatusOK, code)
	assert.NotNil(t, out["linked"], "delete у path-поля не сработал: список снова")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/backend/request/item.go")), "ItemTag")
}

// Черновик поля с типом DTO: Unlink оставляет пустой тип; переименование DTO переносит ссылку
// черновика на новое имя (№18), без окна.
func TestDtoRenameFollowsDraftField(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)
	draftId := uuid.New().String()
	a.ok("POST", "/api/field/parent/"+ids["endpoint"], map[string]any{"draft": true, "id": draftId, "part": "response", "name": "", "type": "tag"})

	a.ok("PUT", "/api/dto/"+ids["tag"], map[string]any{"name": "label"})
	draft := responseField(a, "item", "create", draftId)
	for _, e := range errorsOf(draft) {
		assert.NotContains(t, e, "type")
	}

	rows := linkedRows(t, a.ok("DELETE", "/api/dto/"+ids["tag"], map[string]any{"preview": true}))
	require.Len(t, rows, 2, "черновик с именем нового типа — в списке наравне с записанным полем")
	assert.Equal(t, true, rows["create / response / "]["draft"])

	code, out := deleteLinked(a, "/api/dto/"+ids["tag"], map[string]string{"create / request / tags": "unlink", "create / response / ": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.Contains(t, errorsOf(responseField(a, "item", "create", draftId)), "type: required")
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/backend/request/item.go")), "Tags []string")
}

// responseField — поле response по id в дереве.
func responseField(a *api, ctlName, epName, id string) map[string]any {
	a.t.Helper()
	for _, s := range services(a) {
		for _, c := range list(s["controllers"]) {
			for _, e := range list(c["endpoints"]) {
				if e["name"] != epName {
					continue
				}
				for _, f := range list(e["response"]) {
					if f["id"] == id {
						return f
					}
				}
			}
		}
	}
	a.t.Fatalf("response field %s not found in tree", id)
	return nil
}

// Незаписанный DTO-тип удаляется тем же путём: черновик поля с его id в списке, Unlink — тип пустой.
func TestDtoDraftDeleteUnlinksDraftField(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)
	draftDto := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ids["controller"], map[string]any{"draft": true, "id": draftDto, "name": ""})
	draftField := uuid.New().String()
	a.ok("POST", "/api/field/parent/"+ids["endpoint"], map[string]any{"draft": true, "id": draftField, "part": "response", "name": "item", "type": draftDto})

	rows := linkedRows(t, a.ok("DELETE", "/api/dto/"+draftDto, map[string]any{"preview": true}))
	require.Len(t, rows, 1)
	assert.Equal(t, true, rows["create / response / item"]["draft"])

	code, out := deleteLinked(a, "/api/dto/"+draftDto, map[string]string{"create / response / item": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	assert.Nil(t, out["linked"])
	assert.Contains(t, errorsOf(responseField(a, "item", "create", draftField)), "type: required")
}

// Незаписанный DTO-тип с именем записанного или без имени: ссылка на него — только id, чужие поля
// (записанного типа, без типа) в список не входят и не меняются.
func TestDtoDraftDeleteKeepsOtherFields(t *testing.T) {
	for _, name := range []string{"tag", ""} {
		t.Run("имя "+name, func(t *testing.T) {
			dir := t.TempDir()
			a, ids := dtoTagAPI(t, dir)
			reqPath := filepath.Join(dir, "shop/backend/request/item.go")
			before := readFile(t, reqPath)
			draftDto := uuid.New().String()
			a.ok("POST", "/api/dto/controller/"+ids["controller"], map[string]any{"draft": true, "id": draftDto, "name": name})
			for fieldName, typ := range map[string]string{"named": "tag", "untyped": "", "mine": draftDto} {
				a.ok("POST", "/api/field/parent/"+ids["endpoint"], map[string]any{"draft": true, "id": uuid.New().String(), "part": "response", "name": fieldName, "type": typ})
			}

			rows := linkedRows(t, a.ok("DELETE", "/api/dto/"+draftDto, map[string]any{"preview": true}))
			assert.Len(t, rows, 1)
			require.Contains(t, rows, "create / response / mine")

			code, out := deleteLinked(a, "/api/dto/"+draftDto, map[string]string{"create / response / mine": "unlink"})
			require.Equal(t, http.StatusOK, code, "%v", out)
			require.Nil(t, out["linked"])
			assert.Equal(t, before, readFile(t, reqPath))
			assert.Empty(t, errorsOf(requestField(a, "item", "create", "tags")))
		})
	}
}

// На удаляемый DTO ссылается только черновик записанного поля: Delete удаляет и записанное,
// Unlink не трогает файл. Path — по записанному полю, а не по источнику в черновике.
func TestDtoDeleteFieldReferencedByDraftOnly(t *testing.T) {
	for _, action := range []string{"delete", "unlink"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			a, ids := dtoTagAPI(t, dir)
			resPath := filepath.Join(dir, "shop/backend/response/item.go")
			noteId, draftDto := uuid.New().String(), uuid.New().String()
			a.ok("POST", "/api/field/parent/"+ids["endpoint"], map[string]any{"id": noteId, "part": "response", "name": "note", "type": "string"})
			a.ok("POST", "/api/dto/controller/"+ids["controller"], map[string]any{"draft": true, "id": draftDto, "name": ""})
			a.ok("PUT", "/api/field/"+noteId, map[string]any{"name": "note", "type": draftDto})
			before := readFile(t, resPath)
			require.Contains(t, before, "Note string")

			code, out := deleteLinked(a, "/api/dto/"+draftDto, map[string]string{"create / response / note": action})
			require.Equal(t, http.StatusOK, code, "%v", out)
			assert.Nil(t, out["linked"])
			if action == "delete" {
				assert.NotContains(t, readFile(t, resPath), "Note")
				return
			}
			assert.Equal(t, before, readFile(t, resPath))
			assert.Contains(t, errorsOf(responseField(a, "item", "create", noteId)), "type: required")
		})
	}
}

// Записанное поле типа DTO, в черновике тип другой: Unlink меняет только файл, Delete удаляет обе версии.
func TestDtoDeleteFieldReferencedByFileOnly(t *testing.T) {
	for _, action := range []string{"delete", "unlink"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			a, ids := dtoTagAPI(t, dir)
			draftDto := uuid.New().String()
			a.ok("POST", "/api/dto/controller/"+ids["controller"], map[string]any{"draft": true, "id": draftDto, "name": ""})
			fieldId := requestField(a, "item", "create", "tags")["id"].(string)
			a.ok("PUT", "/api/field/"+fieldId, map[string]any{"name": "tags", "type": draftDto, "source": "body"})

			code, out := deleteLinked(a, "/api/dto/"+ids["tag"], map[string]string{"create / request / tags": action})
			require.Equal(t, http.StatusOK, code, "%v", out)
			src := readFile(t, filepath.Join(dir, "shop/backend/request/item.go"))
			if action == "delete" {
				assert.NotContains(t, src, "Tags")
				return
			}
			assert.Contains(t, src, "Tags []string")
			assert.Equal(t, draftDto, requestField(a, "item", "create", "tags")["type"])
		})
	}
}

// Path-поле определяется записью в файле: в черновике источник другой — всё равно только Unlink.
func TestDtoDeletePathFieldDraftSource(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)
	a.ok("POST", "/api/endpoint/controller/"+ids["controller"], map[string]any{"draft": true, "id": uuid.New().String(), "name": "get", "method": "GET", "path": "/:code"})
	draftDto := uuid.New().String()
	a.ok("POST", "/api/dto/controller/"+ids["controller"], map[string]any{"draft": true, "id": draftDto, "name": ""})
	codeId := requestField(a, "item", "get", "code")["id"].(string)
	a.ok("PUT", "/api/field/"+codeId, map[string]any{"name": "code", "type": draftDto, "source": "query"})

	rows := linkedRows(t, a.ok("DELETE", "/api/dto/"+draftDto, map[string]any{"preview": true}))
	require.Contains(t, rows, "get / request / code")
	assert.Equal(t, []any{"unlink"}, rows["get / request / code"]["actions"])
}

// Записанный DTO удаляется вместе с записью в файл: поле int, тип которого меняет только
// черновик (имя неверное, не записан), Unlink в файле не трогает.
func TestDtoDeleteUnlinkKeepsWrittenType(t *testing.T) {
	dir := t.TempDir()
	a, ids := dtoTagAPI(t, dir)
	noteId := uuid.New().String()
	a.ok("POST", "/api/field/parent/"+ids["endpoint"], map[string]any{"id": noteId, "part": "response", "name": "note", "type": "int"})
	a.ok("PUT", "/api/field/"+noteId, map[string]any{"name": "", "type": "tag"})

	code, out := deleteLinked(a, "/api/dto/"+ids["tag"], map[string]string{"create / request / tags": "unlink", "create / response / ": "unlink"})
	require.Equal(t, http.StatusOK, code, "%v", out)
	require.Nil(t, out["linked"])
	assert.Contains(t, readFile(t, filepath.Join(dir, "shop/backend/response/item.go")), "Note int")
	assert.Contains(t, errorsOf(responseField(a, "item", "create", noteId)), "type: required")
}
