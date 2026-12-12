package controller_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Имя FK-колонки — <таблица>_<pk цели>; занятое имя даёт следующий свободный номер (user_id_2).
func TestFkNameSuggestsNextFreeNumber(t *testing.T) {
	dir := t.TempDir()
	a := newAPI(t, dir)
	sid := uuid.New().String()
	userId := uuid.New().String()
	profileId := uuid.New().String()
	a.ok("POST", "/api/service", map[string]any{"id": sid, "name": "shop"})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": userId, "name": "user"})
	a.ok("POST", "/api/entity/service/"+sid, map[string]any{"id": profileId, "name": "profile"})
	fkId := uuid.New().String()
	a.ok("POST", "/api/attribute/entity/"+profileId, map[string]any{"id": fkId, "name_db": "user_id", "type": "fk", "fk_table": "user"})

	out := a.ok("POST", "/api/attribute/name", map[string]any{"entity_id": profileId, "id": uuid.New().String(), "fk_table": "user"})

	assert.Equal(t, "user_id_2", out["name"])
	own := a.ok("POST", "/api/attribute/name", map[string]any{"entity_id": profileId, "id": fkId, "fk_table": "user"})
	assert.Equal(t, "user_id", own["name"])
}
