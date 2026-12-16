package controller_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Строки связей и предупреждений несут имя сервиса, которому принадлежит узел (контракт окна).
func TestLinkRowsCarryServiceName(t *testing.T) {
	a, _ := userProfile(t, t.TempDir())
	linked := pkLinked(a, attributeNamed(a, "user", "id")["id"].(string), toUuid)
	require.NotNil(t, linked)

	rows := list(linked["links"])
	require.NotEmpty(t, rows)
	for _, l := range rows {
		assert.Equal(t, "shop", l["service"], l["text"])
	}
}
