package repository

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
	"github.com/vologzhan/maker/template"
)

func TestFieldsAndDtosForgottenWithParents(t *testing.T) {
	dir := t.TempDir()
	tpl, err := template.New(os.DirFS("../../templates"), "maker")
	require.NoError(t, err)
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	rep := New(models.TemplateSet{Name: "maker", Template: tpl, Node: node, SrcDir: dir})
	root, err := rep.Root("")
	require.NoError(t, err)

	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	ctl, err := models.NewController(svc, uuid.New(), "item", "")
	require.NoError(t, err)
	ep, err := models.NewEndpoint(ctl, uuid.New(), "get", "GET", "/:id")
	require.NoError(t, err)
	dto, err := models.NewDto(ctl, uuid.New(), "tag")
	require.NoError(t, err)
	prop, err := models.NewDtoField(dto, uuid.New(), "label", typeconv.FieldType{Name: "string"})
	require.NoError(t, err)
	req, err := ep.Request()
	require.NoError(t, err)

	rep.CreateController(ctl)
	rep.CreateEndpoint(ep)
	rep.CreateField(req[0])
	rep.CreateDto(dto)
	rep.CreateField(prop)

	got, err := rep.Field(prop.Id())
	require.NoError(t, err)
	assert.Same(t, prop, got)
	gotDto, err := rep.Dto(dto.Id())
	require.NoError(t, err)
	assert.Same(t, dto, gotDto)

	rep.DeleteEndpoint(ep)
	_, err = rep.Field(req[0].Id())
	assert.Error(t, err, "поле удалённого endpoint забыто")
	_, err = rep.Field(prop.Id())
	assert.NoError(t, err)

	rep.DeleteController(ctl)
	_, err = rep.Dto(dto.Id())
	assert.Error(t, err)
	_, err = rep.Field(prop.Id())
	assert.Error(t, err)

	rep.CreateField(prop)
	rep.DeleteField(prop)
	_, err = rep.Field(prop.Id())
	assert.Error(t, err)
}
