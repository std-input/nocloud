package middleware

import (
	"stdinput/storage_servvice/config"

	"github.com/gofiber/fiber/v3"
)

func InternalAuth(c fiber.Ctx) error {
	key := c.Get("X-Internal-Key")
	if key == "" || key != config.GetAPIKey() {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}
	return c.Next()
}
