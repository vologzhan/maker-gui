package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/backend/models"
)

func entityNodeId(t *testing.T, tree *Tree, name string) uuid.UUID {
	t.Helper()
	for _, s := range tree.Services {
		for _, e := range s.Entities {
			if e.Values.Name == name {
				return e.Id
			}
		}
	}
	t.Fatalf("entity %s not found", name)
	return uuid.Nil
}

func TestDraftsSurviveReload(t *testing.T) {
	dir := t.TempDir()
	rep := New(templateSet(t, "go", dir))
	root, err := rep.Root("")
	require.NoError(t, err)
	svc, err := models.NewService(root, uuid.New(), "shop")
	require.NoError(t, err)
	product, err := models.NewEntity(svc, uuid.New(), "product", nil, nil, uuid.New(), models.NewPkValues())
	require.NoError(t, err)
	order, err := models.NewEntity(svc, uuid.New(), "order", nil, nil, uuid.New(), models.NewPkValues())
	require.NoError(t, err)
	require.NoError(t, svc.Flush())
	mustTree(t, rep)

	rep.entityDrafts.save(product.Id(), svc.Id(), models.EntityValues{Name: "Bad name"})
	colId := uuid.New()
	rep.attrDrafts.save(colId, product.Id(), models.AttributeValues{NameDb: "title"})
	rep.entityDrafts.save(order.Id(), svc.Id(), models.EntityValues{Name: "orders"})
	orderColId := uuid.New()
	rep.attrDrafts.save(orderColId, order.Id(), models.AttributeValues{NameDb: "total"})
	newEntityId := uuid.New()
	rep.entityDrafts.save(newEntityId, svc.Id(), models.EntityValues{})
	newColId := uuid.New()
	rep.attrDrafts.save(newColId, newEntityId, models.AttributeValues{NameDb: "x"})

	require.NoError(t, os.Remove(filepath.Join(dir, "shop/entity/order.go")))
	require.NoError(t, rep.Reload())
	tree := mustTree(t, rep)

	productId := entityNodeId(t, tree, "Bad name")
	require.NotEqual(t, product.Id(), productId, "перечитывание меняет id")
	d := rep.EntityDraft(productId)
	require.NotNil(t, d, "черновик над таблицей доступен по новому id")
	assert.Equal(t, "Bad name", d.Values.Name)
	assert.Nil(t, rep.EntityDraft(product.Id()))
	col := rep.AttributeDraft(colId)
	require.NotNil(t, col, "черновик колонки записанной таблицы переживает перечитывание")
	assert.Equal(t, productId, col.ParentId)

	assert.Nil(t, rep.EntityDraft(order.Id()), "таблица удалена с диска — черновик отброшен")
	assert.Nil(t, rep.AttributeDraft(orderColId), "дети отброшенного отброшены")

	newEntity := rep.EntityDraft(newEntityId)
	require.NotNil(t, newEntity, "незаписанная таблица остаётся с прежним id")
	assert.Equal(t, serviceIdOf(t, tree), newEntity.ParentId)
	assert.NotNil(t, rep.AttributeDraft(newColId), "ребёнок незаписанной таблицы остаётся")
}

func serviceIdOf(t *testing.T, tree *Tree) uuid.UUID {
	t.Helper()
	require.Len(t, tree.Services, 1)
	return tree.Services[0].Id
}

func TestDeleteDraftWithDescendants(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)
	ctlDraft := uuid.New()
	rep.controllerDrafts.save(ctlDraft, svc.Id(), models.ControllerValues{Name: "order"})
	epId := uuid.New()
	rep.endpointDrafts.save(epId, ctlDraft, models.EndpointValues{Name: "get"})
	fieldId := uuid.New()
	rep.fieldDrafts.save(fieldId, epId, models.FieldValues{Part: models.PartRequest, Name: "id"})
	otherEp := uuid.New()
	rep.endpointDrafts.save(otherEp, ctl.Id(), models.EndpointValues{Name: "list"})

	assert.True(t, rep.DeleteDraft(ctlDraft))
	assert.Nil(t, rep.ControllerDraft(ctlDraft))
	assert.Nil(t, rep.EndpointDraft(epId))
	assert.Nil(t, rep.FieldDraft(fieldId))
	assert.NotNil(t, rep.EndpointDraft(otherEp), "чужие черновики остаются")
	assert.False(t, rep.DeleteDraft(ctlDraft))

	underWritten := uuid.New()
	rep.fieldDrafts.save(underWritten, otherEp, models.FieldValues{Part: models.PartRequest, Name: "q"})
	rep.DeleteDraft(ctl.Id())
	assert.Nil(t, rep.EndpointDraft(otherEp), "черновики детей записанного узла удаляются вместе с ним")
	assert.Nil(t, rep.FieldDraft(underWritten))
}
