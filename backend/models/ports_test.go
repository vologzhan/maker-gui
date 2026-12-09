package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-gui/backend/models"
)

func TestNextPort(t *testing.T) {
	assert.Equal(t, 5441, models.NextPort([]string{"POSTGRES_PORT=5433", "POSTGRES_PORT=5440"}, "POSTGRES_PORT", 5432))
	assert.Equal(t, 5432, models.NextPort(nil, "POSTGRES_PORT", 5432))
	assert.Equal(t, 5432, models.NextPort([]string{"HTTP_PORT=8080", "POSTGRES_PORTX=9000", "POSTGRES_PORT=abc"}, "POSTGRES_PORT", 5432))
	assert.Equal(t, 8082, models.NextPort([]string{" HTTP_PORT= 8081 "}, "HTTP_PORT", 8080))
}
