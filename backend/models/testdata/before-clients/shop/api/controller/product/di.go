package product

import (
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/shop/repository"
	"github.com/vologzhan/shop/util/http"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	g := server.Group("/api/product")

	http.Add(g, http.MethodGet, "/list", (&List{ /* todo di */ }).Handle)
}
