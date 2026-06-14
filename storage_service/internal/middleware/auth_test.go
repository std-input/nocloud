package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"stdinput/storage_servvice/config"

	"github.com/gofiber/fiber/v3"
)

func TestInternalAuthValid(t *testing.T) {
	t.Setenv("API_KEY", "test-api-key-123")
	config.Load()

	app := fiber.New()
	app.Use(InternalAuth)
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Internal-Key", "test-api-key-123")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestInternalAuthMissing(t *testing.T) {
	t.Setenv("API_KEY", "test-api-key-123")
	config.Load()

	app := fiber.New()
	app.Use(InternalAuth)
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestInternalAuthWrong(t *testing.T) {
	t.Setenv("API_KEY", "test-api-key-123")
	config.Load()

	app := fiber.New()
	app.Use(InternalAuth)
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Internal-Key", "wrong-key")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
