package api

import (
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"log"
	"ticket-counter/config"
)

func Bind(c *config.Container) {
	c.Fiber.Use(logger.New())
	c.Fiber.Use(recover.New())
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
