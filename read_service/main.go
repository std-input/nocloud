package main

import (
	"log"

	"stdinput/read_service/internal/config"
	"stdinput/read_service/internal/database"
	"stdinput/read_service/internal/handlers"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
)

func main() {
	config.Load()
	database.Connect(config.GetDatabaseURL())
	database.AutoMigrate()

	app := fiber.New()
	app.Use(jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{
			Key: []byte(config.GetSecretKey()),
		},
	}))

	api := app.Group("/api/read")
	api.Get("/files/*", handlers.DownloadByPath)
	api.Get("/list", handlers.ListDir)

	log.Fatal(app.Listen(":" + config.Get("PORT")))
}
