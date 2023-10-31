package api

import (
	"ticket-counter/config"

	sLogger "gitlab.com/quero2ingressos/services/ingressostools/common/logger"
)

func RegisterEndpoints(c *config.Container, log sLogger.LogEngine) {

	v1 := c.Fiber.Group("/v1")
	v1.Group("/health").Get("/", c.Controllers.Health)

	v1.Group("/orders").
		Post("/place", c.Controllers.OrderController.PlaceOrder).
		Post("/pay/:id", c.Controllers.OrderController.PayForOrder).
		Delete("/cancel/:id", c.Controllers.OrderController.CancelOrder).
		Get("/:id", c.Controllers.OrderController.GetOrder)

	v1.Group("/lots").
		Post("/load", c.Controllers.LotsController.Load).
		Post("/increase", c.Controllers.LotsController.Increase).
		Delete("/:id", c.Controllers.LotsController.DeleteLot).
		Get("/:id", c.Controllers.LotsController.GetLot).
		Patch("/open/:id", c.Controllers.LotsController.OpenLot).
		Patch("/close/:id", c.Controllers.LotsController.CloseLot)

}
