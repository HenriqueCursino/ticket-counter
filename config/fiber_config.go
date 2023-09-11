package config

import (
	"github.com/gofiber/fiber/v2"
	"ticket-counter/util/fiberutil"
)

func ProvideFiber(c *Container) {
	c.Fiber = fiber.New(fiber.Config{
		ErrorHandler: fiberutil.ErrorHandler,
	})
}
