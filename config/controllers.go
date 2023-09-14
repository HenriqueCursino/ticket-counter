package config

import (
	"github.com/gofiber/fiber/v2"
	"log"
	"net/http"
	"ticket-counter/app/api/controllers"
)

type Controllers struct {
	Health          fiber.Handler
	OrderController controllers.OrderController
	LotsController  controllers.LotsController
}

func Health(c *fiber.Ctx) error {
	// TODO: check database and kafka availability
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status": "OK",
	})
}

func NewControllers() *Controllers {
	log.Printf("creating controllers")
	var c = Controllers{
		Health,
		controllers.NewOrderController(),
		controllers.NewLotsController(),
	}

	return &c
}
