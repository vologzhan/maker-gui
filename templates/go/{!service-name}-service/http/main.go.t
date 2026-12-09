package main

import (
	"log"
	"▶service-name◀-service/http/controller"
	"▶service-name◀-service/shared/env"
	"▶service-name◀-service/shared/postgres/repositories"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	if err := env.ReadPath("../.env"); err != nil {
		log.Fatal(err)
	}

	reps, db := repositories.New(env.Postgres())
	defer db.Close()

	server := echo.New()
	server.Use(middleware.RequestLogger())

	controller.New(server, reps)

	if err := server.Start(":" + env.HttpPort()); err != nil {
		log.Print(err)
	}
}
