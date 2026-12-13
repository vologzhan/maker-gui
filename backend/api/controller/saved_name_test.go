package controller_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Имя стёрто: name — пустое из черновика, saved_name — имя на диске, у узлов всех видов; у
// колонки saved_type — тип на диске.
func TestSavedNameOfErased(t *testing.T) {
	a := newAPI(t, t.TempDir())
	newServiceWithEndpoint(t, a)
	serviceId := services(a)[0]["id"].(string)
	entityId, columnId := uuid.New().String(), uuid.New().String()
	a.ok("POST", "/api/entity/service/"+serviceId, map[string]any{"id": entityId, "name": "post"})
	a.ok("POST", "/api/attribute/entity/"+entityId, map[string]any{"id": columnId, "name_db": "title", "type": "text"})
	controllerOf := func() map[string]any { return list(services(a)[0]["controllers"])[0] }
	controllerId := controllerOf()["id"].(string)
	fileId := newFile(a, serviceId, "response", "common")
	dtoId := newDto(a, fileId, "badge")
	fieldId := newField(a, dtoId, map[string]any{"name": "label", "type": "string"})

	endpoint := list(controllerOf()["endpoints"])[0]
	names := map[string]any{"controller": controllerOf()["name"], "endpoint": endpoint["name"]}
	a.ok("PUT", "/api/field/"+fieldId, map[string]any{"name": "", "type": "string"})
	a.ok("PUT", "/api/dto/"+dtoId, map[string]any{"name": ""})
	a.ok("PUT", "/api/dto-file/"+fileId, map[string]any{"name": ""})
	a.ok("PUT", "/api/endpoint/"+endpoint["id"].(string), map[string]any{"name": "", "method": endpoint["method"], "path": endpoint["path"]})
	a.ok("PUT", "/api/controller/"+controllerId, map[string]any{"name": "", "path": controllerOf()["path"]})
	a.ok("PUT", "/api/attribute/"+columnId, map[string]any{"name_db": "", "type": "int"})
	a.ok("PUT", "/api/entity/"+entityId, map[string]any{"name": ""})

	entity := list(services(a)[0]["entities"])[0]
	require.Len(t, list(entity["attributes"]), 2)
	column := list(entity["attributes"])[1]
	assert.Equal(t, "", column["name_db"])
	assert.Equal(t, "title", column["saved_name"])
	assert.Equal(t, "int", column["type"])
	assert.Equal(t, "text", column["saved_type"])
	file := byName(t, list(services(a)[0]["responses"]), "saved_name", "common")
	dto := list(file["dtos"])[0]
	for want, node := range map[string]map[string]any{
		"post": entity, "common": file, "badge": dto, "label": list(dto["fields"])[0],
		names["controller"].(string): controllerOf(), names["endpoint"].(string): list(controllerOf()["endpoints"])[0],
	} {
		assert.Equal(t, "", node["name"], want)
		assert.Equal(t, want, node["saved_name"])
	}
}

// Узла ещё нет на диске — saved_name пустой.
func TestSavedNameOfDraft(t *testing.T) {
	a := newAPI(t, t.TempDir())
	serviceId := newShopService(t, a)
	newDraftTable(a, serviceId)
	entity := entitiesOf(a, serviceId)[0]
	assert.Equal(t, "", entity["saved_name"])
	assert.Equal(t, "", list(entity["attributes"])[0]["saved_name"])
}
