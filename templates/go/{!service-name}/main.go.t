package main

import (
	"log"
	"▶service-name◀/controller"
	"▶service-name◀/util/env"
	"▶service-name◀/repository"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	if err := env.ReadPath(".env"); err != nil {
		log.Fatal(err)
	}

	rep, db := repository.New(env.Postgres())
	defer db.Close()

	server := echo.New()
	server.Use(middleware.RequestLogger())

	controller.New(server, rep)

	if err := server.Start(":" + env.HttpPort()); err != nil {
		log.Print(err)
	}
}
