package main

import (
	"context"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/vologzhan/shop/api/controller"
	"github.com/vologzhan/shop/repository"
	"github.com/vologzhan/shop/util/env"
	"github.com/vologzhan/shop/util/migrate"
)

func main() {
	if err := env.ReadPath(".env"); err != nil {
		log.Fatal(err)
	}

	rep, db := repository.New(env.Postgres())
	defer db.Close()

	// go run . migrate up|down
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if err := migrate.Run(context.Background(), db, env.MigrationsDir(), os.Args[2:]); err != nil {
			log.Print(err)
			db.Close()
			os.Exit(1)
		}
		return
	}

	server := echo.New()
	server.Use(middleware.RequestLogger())

	controller.New(server, rep)

	if err := server.Start(":" + env.HttpPort()); err != nil {
		log.Print(err)
	}
}
