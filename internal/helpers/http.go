package helpers

import "github.com/gofiber/fiber/v2"

// JSONError writes a small JSON error response with the provided status code.
func JSONError(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"error": msg})
}
