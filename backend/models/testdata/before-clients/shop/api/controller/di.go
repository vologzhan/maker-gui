package controller

import (
	"github.com/labstack/echo/v4"
	product "github.com/vologzhan/shop/api/controller/product"
	"github.com/vologzhan/shop/repository"
)

func New(server *echo.Echo, rep *repository.Repositories) {
	product.New(server, rep)
}
