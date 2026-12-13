package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

func errorNames(errs models.FieldErrors) []string {
	out := []string{}
	for _, e := range errs {
		out = append(out, e.Name)
	}
	return out
}

// errorTexts — ошибки в виде «поле: сообщение» (без служебных признаков).
func errorTexts(errs models.FieldErrors) []string {
	out := []string{}
	for _, e := range errs {
		out = append(out, e.Name+": "+e.Message)
	}
	return out
}

func TestControllerDraftNameTaken(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)
	first, second := uuid.New(), uuid.New()
	rep.controllerDrafts.save(first, svc.Id(), models.ControllerValues{Name: "order"})
	v := models.ControllerValues{Name: "order"}
	rep.controllerDrafts.save(second, svc.Id(), v)

	errs, err := rep.ControllerErrors(svc.Id(), second, v)
	require.NoError(t, err)
	assert.Equal(t, models.FieldErrors{{Name: "name", Message: "controller 'order' already exists"}}, errs)

	errs, err = rep.ControllerErrors(svc.Id(), ctl.Id(), models.ControllerValues{Name: "item"})
	require.NoError(t, err)
	assert.Empty(t, errs, "своё имя на диске не занято")

	rep.controllerDrafts.save(ctl.Id(), svc.Id(), models.ControllerValues{Name: "goods"})
	errs, err = rep.ControllerErrors(svc.Id(), uuid.New(), models.ControllerValues{Name: "item"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "имя на диске переименованного соседа занято")
	errs, err = rep.ControllerErrors(svc.Id(), uuid.New(), models.ControllerValues{Name: "goods"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "имя черновика соседа занято")
}

func goShop(t *testing.T) (*Repositories, *models.Service, *models.Entity) {
	t.Helper()
	rep := New(templateSet(t, "go", t.TempDir()))
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	product, err := models.NewEntity(svc, uuid.New(), "product", uuid.New(), models.NewPkValues())
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	mustTree(t, rep)
	return rep, svc, product
}

func TestAttributeErrorsInContext(t *testing.T) {
	rep, svc, product := goShop(t)
	draftEntity := uuid.New()
	rep.entityDrafts.save(draftEntity, svc.Id(), models.EntityValues{Name: "order"})
	fk := typeconv.ColumnType{Name: typeconv.ColumnFk}

	errs, err := rep.AttributeErrors(product.Id(), uuid.New(), models.AttributeValues{NameDb: "order_id", Type: fk, FkTable: draftEntity.String()})
	require.NoError(t, err)
	assert.Equal(t, []string{"fk_table: table 'order' is not saved"}, errorTexts(errs))

	errs, err = rep.AttributeErrors(product.Id(), uuid.New(), models.AttributeValues{NameDb: "x_id", Type: fk, FkTable: "nope"})
	require.NoError(t, err)
	assert.Equal(t, models.FieldErrors{{Name: "fk_table", Message: "table 'nope' not found"}}, errs)

	rep.entityDrafts.save(product.Id(), svc.Id(), models.EntityValues{Name: "goods"})
	errs, err = rep.AttributeErrors(product.Id(), uuid.New(), models.AttributeValues{NameDb: "y_id", Type: fk, FkTable: product.Id().String()})
	require.NoError(t, err)
	assert.Equal(t, []string{"fk_table"}, errorNames(errs), "записанная таблица — только по имени")

	errs, err = rep.AttributeErrors(draftEntity, uuid.New(), models.AttributeValues{NameDb: "product_id", Type: fk, FkTable: "product"})
	require.NoError(t, err)
	assert.Empty(t, errs, "колонка таблицы-черновика ссылается на записанную таблицу")

	errs, err = rep.AttributeErrors(product.Id(), uuid.New(), models.AttributeValues{NameDb: "id", Type: typeconv.ColumnType{Name: "text"}})
	require.NoError(t, err)
	assert.Equal(t, []string{"name_db"}, errorNames(errs), "имя занято записанной колонкой")

	errs, err = rep.AttributeErrors(product.Id(), uuid.New(), models.AttributeValues{NameDb: ""})
	require.NoError(t, err)
	assert.Equal(t, []string{"name_db", "type"}, errorNames(errs), "собственные ошибки входят в результат")
}

func TestServiceAndEntityErrorsInContext(t *testing.T) {
	rep, svc, product := goShop(t)

	errs, err := rep.ServiceErrors(uuid.New(), models.ServiceValues{Name: "shop"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs))
	rep.serviceDrafts.save(uuid.New(), uuid.Nil, models.ServiceValues{Template: "go", Name: "blog"})
	errs, err = rep.ServiceErrors(uuid.New(), models.ServiceValues{Template: "go", Name: "blog"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "имя черновика сервиса занято")

	errs, err = rep.EntityErrors(svc.Id(), uuid.New(), models.EntityValues{Name: "product"})
	require.NoError(t, err)
	assert.Equal(t, models.FieldErrors{{Name: "name", Message: "table 'product' already exists"}}, errs)
	errs, err = rep.EntityErrors(svc.Id(), product.Id(), models.EntityValues{Name: "product"})
	require.NoError(t, err)
	assert.Empty(t, errs)
}
