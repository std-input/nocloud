package main

import (
	"log"

	"stdinput/upload_service/internal/config"
	"stdinput/upload_service/internal/database"
	"stdinput/upload_service/internal/handlers"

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

	api := app.Group("/api/upload")

	api.Post("/init", handlers.InitUpload)
	api.Delete("/dir", handlers.DeleteDir)
	api.Put("/:id/chunks/:index", handlers.UploadChunk)
	api.Get("/:id/status", handlers.GetStatus)
	api.Post("/:id/complete", handlers.CompleteUpload)
	api.Delete("/:id", handlers.CancelUpload)
	api.Get("/files", handlers.ListFiles)

	log.Fatal(app.Listen(":" + config.Get("PORT")))
}
