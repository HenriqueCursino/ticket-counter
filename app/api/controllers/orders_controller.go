package controllers

import (
	"github.com/gofiber/fiber/v2"
	"ticket-counter/pkg/api/requests"
	"ticket-counter/pkg/service"
)

type OrderController interface {
	PlaceOrder(ctx *fiber.Ctx) error
	PayForOrder(ctx *fiber.Ctx) error
	CancelOrder(ctx *fiber.Ctx) error
}

type orderController struct {
	orderService service.OrderService
}

func (o orderController) PlaceOrder(ctx *fiber.Ctx) error {
	var request requests.Order
	err := ctx.BodyParser(&request)
	if err != nil {
		return err
	}

	return o.orderService.PlaceOrder(request)

}

func (o orderController) PayForOrder(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	return o.orderService.PayedForOrder(id)
}

func (o orderController) CancelOrder(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	return o.orderService.CancelOrder(id)
}

func NewOrderController() OrderController {
	return &orderController{
		orderService: service.NewOrderService(),
	}
}
