package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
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

func goShop(t *testing.T) (*Repository, *models.Service, *models.Entity) {
	t.Helper()
	rep := New(templateSet(t, "go", t.TempDir()))
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	product, err := models.NewEntity(svc, uuid.New(), "product", nil, nil, uuid.New(), models.NewPkValues())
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

func TestEndpointDtoFieldErrorsInContext(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)
	epId := uuid.New()
	rep.endpointDrafts.save(epId, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"})
	dtoDraft := uuid.New()
	rep.dtoDrafts.save(dtoDraft, ctl.Id(), models.DtoValues{Name: "tag"})

	errs, err := rep.EndpointErrors(ctl.Id(), uuid.New(), models.EndpointValues{Name: "get", Method: "GET"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "имя черновика endpoint занято")
	errs, err = rep.EndpointErrors(ctl.Id(), uuid.New(), models.EndpointValues{Name: "tag", Method: "GET"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "имя DTO занято")

	errs, err = rep.DtoErrors(ctl.Id(), uuid.New(), models.DtoValues{Name: "get"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "имя endpoint занято")
	errs, err = rep.DtoErrors(ctl.Id(), uuid.New(), models.DtoValues{Name: "int"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "скаляр")

	body := models.FieldValues{Part: models.PartRequest, Name: "id", Type: scalarType("int"), Source: "body"}
	errs, err = rep.FieldErrorsOf(epId, uuid.New(), body)
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "занято параметром path черновика endpoint")

	ref := models.FieldValues{Part: models.PartResponse, Name: "tags", Type: scalarType(dtoDraft.String())}
	errs, err = rep.FieldErrorsOf(epId, uuid.New(), ref)
	require.NoError(t, err)
	assert.Equal(t, []string{"type: DTO type 'tag' is not saved"}, errorTexts(errs))

	ctlDraft := uuid.New()
	rep.controllerDrafts.save(ctlDraft, svc.Id(), models.ControllerValues{Name: "order"})
	errs, err = rep.EndpointErrors(ctlDraft, uuid.New(), models.EndpointValues{Name: "get", Method: "GET"})
	require.NoError(t, err)
	assert.Empty(t, errs, "у другого контроллера свои имена")
}

func TestEndpointNameUniqueInServiceWithSharedTypes(t *testing.T) {
	set := templateSet(t, "go", t.TempDir())
	set.SharedTypes = true
	rep := New(set)
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	ctl, err := models.NewController(svc, uuid.New(), "item", "")
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	mustTree(t, rep)

	ctlDraft := uuid.New()
	rep.controllerDrafts.save(ctlDraft, svc.Id(), models.ControllerValues{Name: "order"})
	rep.endpointDrafts.save(uuid.New(), ctlDraft, models.EndpointValues{Name: "list", Method: "GET"})

	errs, err := rep.EndpointErrors(ctl.Id(), uuid.New(), models.EndpointValues{Name: "list", Method: "GET"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name"}, errorNames(errs), "общие типы: имя занято endpoint другого контроллера")
}

func TestTreeDraftsOfAllKinds(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)
	ctlDraft := uuid.New()
	rep.controllerDrafts.save(ctlDraft, svc.Id(), models.ControllerValues{Path: "/v1/orders"})
	epDraft := uuid.New()
	rep.endpointDrafts.save(epDraft, ctlDraft, models.EndpointValues{Name: "get", Method: "GET", Path: "/:id"})
	dtoDraft := uuid.New()
	rep.dtoDrafts.save(dtoDraft, ctl.Id(), models.DtoValues{Name: "tag"})
	fieldId := uuid.New()
	rep.fieldDrafts.save(fieldId, dtoDraft, models.FieldValues{Part: models.PartDto, Name: "self", Type: scalarType(dtoDraft.String())})
	rep.controllerDrafts.save(ctl.Id(), svc.Id(), models.ControllerValues{Name: "goods"})
	svcDraft := uuid.New()
	rep.serviceDrafts.save(svcDraft, uuid.Nil, models.ServiceValues{Template: "maker", Name: "blog"})

	tree := mustTree(t, rep)
	require.Len(t, tree.Services, 2)
	assert.Equal(t, svcDraft, tree.Services[1].Id, "черновик сервиса — в конце списка")
	assert.True(t, tree.Services[1].Draft)
	assert.True(t, tree.Services[1].Caps.Controllers, "возможности — по шаблону набора")

	ctls := tree.Services[0].Controllers
	require.Len(t, ctls, 2)
	assert.Equal(t, ctl.Id(), ctls[0].Id)
	assert.True(t, ctls[0].Draft, "черновик поверх записанного контроллера")
	assert.Equal(t, "goods", ctls[0].Values.Name)
	assert.Empty(t, ctls[0].Errors)

	assert.Equal(t, ctlDraft, ctls[1].Id)
	assert.True(t, ctls[1].Draft)
	assert.Equal(t, models.FieldErrors{{Name: "name", Message: "required"}}, ctls[1].Errors)
	require.Len(t, ctls[1].Endpoints, 1, "дети незаписанного контроллера")
	assert.Equal(t, "/v1/orders/:id", ctls[1].Endpoints[0].FullPath)

	require.Len(t, ctls[0].Dtos, 1)
	dto := ctls[0].Dtos[0]
	assert.True(t, dto.Draft)
	require.Len(t, dto.Fields, 1)
	assert.Equal(t, "tag", dto.Fields[0].Values.Type.Name, "ссылка на черновик — текущим именем")
	assert.Equal(t, []string{"type: DTO type 'tag' is not saved"}, errorTexts(dto.Fields[0].Errors))
}
