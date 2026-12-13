package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

// Удалённый файл забывается вместе с Dto и полями; удаление контроллера Dto не трогает.
func TestFieldsAndDtosForgottenWithParents(t *testing.T) {
	_, rep, _, ctl := makerShop(t)
	file := fileId(t, rep, models.SectionRequest, "item")
	dto := mustPutDto(t, rep, file, "tag")
	field := mustPutField(t, rep, dto, "label", scalarType("string"))

	require.NoError(t, ctl.Delete())
	rep.DeleteController(ctl)
	_, err := rep.Field(field)
	require.NoError(t, err)

	f, err := rep.DtoFile(file)
	require.NoError(t, err)
	require.NoError(t, f.Delete())
	rep.DeleteDtoFile(f)
	for _, get := range []func() error{
		func() error { _, err := rep.DtoFile(file); return err },
		func() error { _, err := rep.Dto(dto); return err },
		func() error { _, err := rep.Field(field); return err },
	} {
		assertHTTPStatus(t, get(), 404)
	}
}

func TestApiForgottenWithService(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)
	file := fileId(t, rep, models.SectionRequest, "item")
	dto := mustPutDto(t, rep, file, "tag")
	rep.DeleteService(svc)
	_, err := rep.DtoFile(file)
	assertHTTPStatus(t, err, 404)
	_, err = rep.Dto(dto)
	assertHTTPStatus(t, err, 404)
	_, err = rep.Controller(ctl.Id())
	assertHTTPStatus(t, err, 404)
}

func fileId(t *testing.T, rep *Repositories, section models.Section, name string) uuid.UUID {
	t.Helper()
	return fileNode(t, rep, section, name).Id
}
