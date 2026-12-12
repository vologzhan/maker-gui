package controller_test

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newItemEndpoint — сервис shop, контроллер item, endpoint archive (POST /archive).
func newItemEndpoint(t *testing.T, a *api) (ctlId, epId string) {
	_, ctlId = newShop(t, a)
	epId = uuid.New().String()
	out := a.ok("POST", "/api/endpoint/controller/"+ctlId, map[string]any{"id": epId, "name": "archive", "method": "POST", "path": "/archive"})
	require.Equal(t, []string{}, errorsOf(out))
	return ctlId, epId
}

// Поле с типом DTO-черновика — черновик с ошибкой type; запись DTO пишет и поле (FAQ 7, 15).
func TestFieldOfDraftDtoType(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	ctlId, epId := newItemEndpoint(t, a)

	dtoId := uuid.New().String()
	out := a.ok("POST", "/api/dto/controller/"+ctlId, map[string]any{"id": dtoId, "name": "", "draft": true})
	assert.Equal(t, []string{"name: required"}, errorsOf(out))

	fieldId := uuid.New().String()
	out = a.ok("POST", "/api/field/parent/"+epId, map[string]any{"id": fieldId, "part": "response", "name": "tags", "type": dtoId, "array": true, "draft": true})
	assert.Equal(t, []string{"type: DTO type '" + dtoId + "' is not saved"}, errorsOf(out))
	response := filepath.Join(dir, "shop/response/item.go")
	assert.NotContains(t, readFile(t, response), "Tags")

	assert.Equal(t, []string{}, errorsOf(a.ok("PUT", "/api/dto/"+dtoId, map[string]any{"name": "tag"})))
	src := readFile(t, response)
	assert.Contains(t, src, "type ItemTag struct")
	assert.Regexp(t, `Tags +\[\]ItemTag`, src)
	field := list(list(controllerNode(a, ctlId)["endpoints"])[0]["response"])[0]
	assert.Equal(t, "tag", field["type"])
	assert.Equal(t, false, field["draft"])
}
