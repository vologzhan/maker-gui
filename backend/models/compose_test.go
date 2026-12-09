package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-gui/backend/models"
)

func TestParseComposePs(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []models.Container
	}{
		{"пустой вывод", "", []models.Container{}},
		{"пустые строки", "\n  \n", []models.Container{}},
		{
			"порты пустые",
			"shop-app-1\tExited (1) 2 minutes ago\t\n",
			[]models.Container{{Name: "shop-app-1", Status: "Exited (1) 2 minutes ago", Ports: ""}},
		},
		{
			"несколько контейнеров, CRLF, без последнего перевода строки",
			"shop-db-1\tUp 5 seconds\t0.0.0.0:5433->5432/tcp, [::]:5433->5432/tcp\r\nshop-app-1\tUp 5 seconds\t0.0.0.0:8080->8080/tcp",
			[]models.Container{
				{Name: "shop-db-1", Status: "Up 5 seconds", Ports: "0.0.0.0:5433->5432/tcp, [::]:5433->5432/tcp"},
				{Name: "shop-app-1", Status: "Up 5 seconds", Ports: "0.0.0.0:8080->8080/tcp"},
			},
		},
		{"только имя", "shop-db-1\n", []models.Container{{Name: "shop-db-1"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, models.ParseComposePs(tt.out))
		})
	}
}
