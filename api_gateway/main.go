package main

import (
	"log"

	"stdinput/nocloud_gateway/internal/config"
	"stdinput/nocloud_gateway/internal/proxy"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

func main() {
	config.Load()

	app := fiber.New()

	app.Use(cors.New())
	app.Use(limiter.New(limiter.Config{
		Max: config.GetRateLimit(),
	}))

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Get("/api/auth", proxy.Forward(config.GetAuthURL()))
	app.Get("/api/auth/*", proxy.Forward(config.GetAuthURL()))
	app.Post("/api/refresh", proxy.Forward(config.GetAuthURL()))
	app.Get("/api/user/:id", proxy.Forward(config.GetAuthURL()))

	app.All("/api/storage/*", proxy.Block)

	app.Use(jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{
			Key: []byte(config.GetSecretKey()),
		},
	}))

	app.Delete("/api/user", proxy.Forward(config.GetAuthURL()))
	app.Put("/api/user", proxy.Forward(config.GetAuthURL()))

	upload := app.Group("/api/upload")
	upload.Post("/init", proxy.Forward(config.GetUploadURL()))
	upload.Put("/:id/chunks/:index", proxy.Forward(config.GetUploadURL()))
	upload.Get("/:id/status", proxy.Forward(config.GetUploadURL()))
	upload.Post("/:id/complete", proxy.Forward(config.GetUploadURL()))
	upload.Delete("/:id", proxy.Forward(config.GetUploadURL()))
	upload.Get("/files", proxy.Forward(config.GetUploadURL()))
	upload.Delete("/dir", proxy.Forward(config.GetUploadURL()))

	read := app.Group("/api/read")
	read.Get("/files/*", proxy.Forward(config.GetReadURL()))
	read.Get("/list", proxy.Forward(config.GetReadURL()))

	log.Fatal(app.Listen(":" + config.GetPort()))
}
