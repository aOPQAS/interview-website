package ddos

import (
	"github.com/gofiber/fiber/v2"
)

const maxBodySize = 2 * 1024 * 1024 // 2MB

func SizeLimitMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Request().Header.ContentLength() > maxBodySize {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"error": "Request body is too large> Max size is 2MB.",
			})
		}
		return c.Next()
	}
}
