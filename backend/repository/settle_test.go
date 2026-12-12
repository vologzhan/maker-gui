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

// Строгое создание, пока другой черновик не записался (ошибка без поля у его id), — ошибки
// узла нет: черновик остаётся, ответ — без error (PLAN Р2).
func TestStrictCreateKeepsDraftWhenOtherDraftFails(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	serviceId := mustTree(t, rep).Services[0].Id
	goodsId := uuid.New()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "shop/backend/request/goods.go"), 0o755))
	_, err := rep.PutController(serviceId, goodsId, models.ControllerValues{Name: "goods"}, PutDraft)
	require.NoError(t, err)

	cartId := uuid.New()
	errs, err := rep.PutController(mustTree(t, rep).Services[0].Id, cartId, models.ControllerValues{Name: "cart"}, PutStrict)
	require.NoError(t, err)
	require.Len(t, errs, 1)
	assert.Equal(t, "", errs[0].Name)
	assert.Equal(t, []string{"goods", "cart"}, controllerDraftNames(t, rep))
}

func controllerDraftNames(t *testing.T, rep *Repository) []string {
	t.Helper()
	var names []string
	for _, s := range mustTree(t, rep).Services {
		for _, c := range s.Controllers {
			if c.Draft {
				names = append(names, c.Values.Name)
			}
		}
	}
	return names
}

// Набор черновика сервиса меняется правкой (Р6): у записанного сервиса набор не меняется.
func TestDraftServiceTemplateCanBeChanged(t *testing.T) {
	dir := t.TempDir()
	rep := New(templateSet(t, "go", dir), templateSet(t, "maker", dir))
	id := uuid.New()
	_, err := rep.PutService(id, models.ServiceValues{Template: "go"}, PutDraft)
	require.NoError(t, err)

	_, err = rep.PutService(id, models.ServiceValues{Template: "maker"}, PutUpdate)
	require.NoError(t, err)
	tree := mustTree(t, rep)
	require.Len(t, tree.Services, 1)
	assert.Equal(t, "maker", tree.Services[0].Values.Template)
}
