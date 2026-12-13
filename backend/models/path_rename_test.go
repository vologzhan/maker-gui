package models_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

// Путь, выведенный из имени, следует за переименованием; заданный вручную — нет (FAQ 15).
func TestRenamingFollowsDerivedPath(t *testing.T) {
	_, _, ctl := newShop(t)

	ep, err := models.NewEndpoint(ctl, uuid.New(), models.EndpointValues{Name: "get", Method: "GET", Path: "/get"})
	require.NoError(t, err)

	require.NoError(t, ctl.Update("product", "/api/item"))
	assert.Equal(t, "/api/product", ctl.Path())

	require.NoError(t, ctl.Update("goods", "/catalog"))
	assert.Equal(t, "/catalog", ctl.Path())

	// пустой путь из запроса — не менять
	require.NoError(t, ctl.Update("items", ""))
	assert.Equal(t, "/catalog", ctl.Path())

	require.NoError(t, ep.Update(models.EndpointValues{Name: "fetch", Method: "GET", Path: "/get"}))
	assert.Equal(t, "/fetch", ep.Path())

	require.NoError(t, ep.Update(models.EndpointValues{Name: "load", Method: "GET", Path: "/:id"}))
	assert.Equal(t, "/:id", ep.Path())
}
