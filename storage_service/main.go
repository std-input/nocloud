package main

import (
	"log"

	"stdinput/storage_servvice/config"
	"stdinput/storage_servvice/handlers"
	"stdinput/storage_servvice/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

func main() {
	config.Load()

	app := fiber.New()

	api := app.Group("/api/storage")
	api.Use(middleware.InternalAuth)

	api.Put("/objects/:bucket/*", handlers.UploadObject)
	api.Get("/objects/:bucket", handlers.ListObjects)
	api.Get("/objects/:bucket/*", handlers.ReadObject)
	api.Head("/objects/:bucket/*", handlers.GetMetadata)
	api.Delete("/objects/:bucket/*", handlers.DeleteObject)

	log.Fatal(app.Listen(":3003"))
}
