package middleware

import (
	"github.com/gofiber/fiber/v2"
)

func Protected(c *fiber.Ctx) error {
	token := c.Get("Authorization")

	if token == "" {
		return c.Status(401).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// (we’ll validate JWT later)
	return c.Next()
}