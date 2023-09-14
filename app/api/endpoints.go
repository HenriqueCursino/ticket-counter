package api

import "ticket-counter/config"

func RegisterEndpoints(c *config.Container) {

	c.Fiber.Group("/v1/orders").
		Get("/health", c.Controllers.Health).
		Post("/place", c.Controllers.OrderController.PlaceOrder).
		Post("/pay", c.Controllers.OrderController.PayForOrder).
		Delete("/cancel/:id", c.Controllers.OrderController.CancelOrder).Group("/v1/lots").
		Post("/load", c.Controllers.LotsController.Load).
		Get("/:id", c.Controllers.LotsController.GetLot).
		Patch("/open", c.Controllers.LotsController.OpenLot).
		Patch("/close", c.Controllers.LotsController.CloseLot)
}
