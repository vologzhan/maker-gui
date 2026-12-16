package main

import (
	"context"
	"log"
	"os"
	"▶Service➡Module≔◀/api/controller"
	"▶Service➡Module≔◀/client"
	"▶Service➡Module≔◀/repository"
	"▶Service➡Module≔◀/util/env"
	"▶Service➡Module≔◀/util/migrate"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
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

	clients := client.New(env.Clients())
	controller.New(server, rep, clients)

	if err := server.Start(":" + env.HttpPort()); err != nil {
		log.Print(err)
	}
}
