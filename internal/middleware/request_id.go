package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestID generates a unique request ID for each incoming request.
// If the client provides an X-Request-Id header, it is reused; otherwise a new UUID is generated.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-Id")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Set("X-Request-Id", requestID)
		c.Locals("requestId", requestID)

		return c.Next()
	}
}
