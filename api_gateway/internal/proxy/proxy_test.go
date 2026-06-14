package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestBlock(t *testing.T) {
	app := fiber.New()
	app.Get("/test", Block)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func TestBlockMethodNotAllowed(t *testing.T) {
	app := fiber.New()
	app.Post("/test", Block)

	// GET instead of POST should return 405 Method Not Allowed
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 404, got %d", resp.StatusCode)
	}
}

func TestBlockAnyMethod(t *testing.T) {
	app := fiber.New()
	app.All("/api/storage/*", Block)

	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD"}
	for _, method := range methods {
		req := httptest.NewRequest(method, "/api/storage/objects/bucket/key", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test(%s) failed: %v", method, err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for %s, got %d", method, resp.StatusCode)
		}
	}
}
