package config

import (
	"github.com/gofiber/fiber/v2"
	"ticket-counter/support/utils/fiberutil"
)

func SetFiber(c *Container) {
	c.Fiber = fiber.New(fiber.Config{
		ErrorHandler: fiberutil.ErrorHandler,
	})
}
