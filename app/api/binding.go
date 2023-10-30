package api

import (
	"log"
	"ticket-counter/config"

	sLogger "gitlab.com/quero2ingressos/services/ingressostools/common/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fibertracer "gopkg.in/DataDog/dd-trace-go.v1/contrib/gofiber/fiber.v2"
)

func Bind(c *config.Container, log sLogger.LogEngine) {
	c.Fiber.Use(logger.New())
	c.Fiber.Use(fibertracer.Middleware())
	c.Fiber.Use(recover.New())

	c.Fiber.Use(LogRequest(log))
}

func LogRequest(log sLogger.LogEngine) fiber.Handler {
	return func(c *fiber.Ctx) error {
		log := log.WithContext(c.Context())

		log.Info("incoming request",
			sLogger.String("clientIp", c.IP()),
			sLogger.String("url", c.OriginalURL()),
			sLogger.BytesString("body", c.Body()),
		)

		return c.Next()
	}
}

func ServerListen(c *config.Container) {
	if err := c.Fiber.Listen(c.Env.ServerAddr()); err != nil {
		log.Printf("error creating listener for server: %s: %s ", c.Env.ServerAddr(), err.Error())
	}
}

func StopServer(c *config.Container) {
	if err := c.Fiber.Shutdown(); err != nil {
		log.Printf("error shuting down server: %s", err)
	}
}
