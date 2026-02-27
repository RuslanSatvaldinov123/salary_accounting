package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		fmt.Println("Metho:" , c.Method())
		fmt.Println("Path:" , c.Path())
		return c.Next()
	}
}