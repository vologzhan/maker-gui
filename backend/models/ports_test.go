package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-gui/backend/models"
)

func TestNextPort(t *testing.T) {
	assert.Equal(t, 5434, models.NextPort([]string{"POSTGRES_PORT=85432", "POSTGRES_PORT=5432", "POSTGRES_PORT=5433"}, 5432))
	assert.Equal(t, 5435, models.NextPort([]string{"POSTGRES_PORT=5432", "POSTGRES_PORT=5433", "HTTP_PORT=5434"}, 5432))
	assert.Equal(t, 5432, models.NextPort(nil, 5432))
	assert.Equal(t, 5432, models.NextPort([]string{"POSTGRES_PORTX=5432", "POSTGRES_PORT=abc", "POSTGRES_PORT=0", "POSTGRES_PORT=65536"}, 5432))
	assert.Equal(t, 8080, models.NextPort([]string{"POSTGRES_PORT=5432", "POSTGRES_PORT=5433"}, 8080))
	assert.Equal(t, 8082, models.NextPort([]string{" HTTP_PORT= 8080 ", " HTTP_PORT=8081 "}, 8080))
}
