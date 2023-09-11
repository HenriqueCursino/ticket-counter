package config

import (
	"github.com/gofiber/fiber/v2"
	"ticket-counter/pkg/api/controllers"
)

type Controllers struct {
	Health          fiber.Handler
	OrderController controllers.OrderController
	LotsController  controllers.LotsController
}
