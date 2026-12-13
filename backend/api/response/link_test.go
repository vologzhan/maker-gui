package response

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

// Строка окна в JSON: пустые списки — [], а не null; владельца нет — null.
func TestLinkRowsJson(t *testing.T) {
	id, owner := uuid.New(), uuid.New()
	raw, err := json.Marshal(LinkRows([]models.Link{
		{Id: id, Text: "a", M2m: true, Owner: owner, Actions: []models.LinkAction{models.ActionKeep}, Default: models.ActionKeep},
		{Id: id, Text: "b"},
	}))
	require.NoError(t, err)

	var rows []map[string]any
	require.NoError(t, json.Unmarshal(raw, &rows))
	assert.Equal(t, true, rows[0]["m2m"])
	assert.Equal(t, owner.String(), rows[0]["owner"])
	assert.Equal(t, []any{"keep"}, rows[0]["actions"])
	assert.Equal(t, false, rows[1]["m2m"])
	assert.Nil(t, rows[1]["owner"])
	for _, key := range []string{"actions", "causes", "used_by"} {
		assert.Equal(t, []any{}, rows[1][key], key)
	}
}
