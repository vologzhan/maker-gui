package service

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/util/http"
)

func New(server *echo.Echo, rep *repository.Repository) {
	g := server.Group("/api/service")

	g.Add(http.MethodGet, "", http.Handler((&List{rep}).Handle))
	g.Add(http.MethodPost, "", http.Handler((&Create{rep}).Handle))
	g.Add(http.MethodPost, "/reload", http.Handler((&Reload{rep}).Handle))
}
