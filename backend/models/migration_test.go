package models_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-gui/backend/models"
)

func TestMigrationName(t *testing.T) {
	now := time.Date(2026, 12, 9, 18, 30, 0, 500, time.FixedZone("MSK", 3*3600))

	assert.Equal(t, "20261209153000", models.MigrationName(now, nil), "UTC, без долей секунды")
	assert.Equal(t, "20261209153000", models.MigrationName(now, []string{"20261209152959.up.sql", "20261209152959.down.sql"}))
	assert.Equal(t, "20261209153001", models.MigrationName(now, []string{"20261209153000.up.sql"}), "то же время — +1 с")
	assert.Equal(t, "20261209160001", models.MigrationName(now, []string{
		"20261209160000.down.sql", "20261209160000.up.sql", "20261209150000.up.sql",
	}), "более позднее время (сдвиг часов) — +1 с от последнего")
	assert.Equal(t, "20261209153000", models.MigrationName(now, []string{"20990101_init.up.sql", "readme.md"}), "имена не по формату не учитываются")
}
