package proxy

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func Forward(target string) fiber.Handler {
	target = strings.TrimRight(target, "/")
	return func(c fiber.Ctx) error {
		u := target + string(c.Request().URI().RequestURI())

		body := c.Body()
		req, err := http.NewRequest(c.Method(), u, bytes.NewReader(body))
		if err != nil {
			return c.Status(502).JSON(fiber.Map{"error": "bad gateway"})
		}

		c.Request().Header.VisitAll(func(k, v []byte) {
			req.Header.Set(string(k), string(v))
		})
		req.Header.Set("X-Forwarded-For", c.IP())
		req.Header.Set("X-Forwarded-Proto", c.Protocol())

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return c.Status(502).JSON(fiber.Map{"error": "upstream unavailable"})
		}
		// resp.Body closed by fasthttp after stream completes

		c.Response().SetStatusCode(resp.StatusCode)
		for k, v := range resp.Header {
			for _, vv := range v {
				c.Response().Header.Set(k, vv)
			}
		}

		c.Response().SetBodyStream(resp.Body, -1)
		return nil
	}
}

func Block(c fiber.Ctx) error {
	return c.Status(403).JSON(fiber.Map{"error": "internal service not accessible"})
}
