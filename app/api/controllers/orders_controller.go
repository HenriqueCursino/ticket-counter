package controllers

import (
	"github.com/gofiber/fiber/v2"
	"log"
	"net/http"
	"ticket-counter/app/api/requests"
	"ticket-counter/app/service"
)

type OrderController interface {
	PlaceOrder(ctx *fiber.Ctx) error
	PayForOrder(ctx *fiber.Ctx) error
	CancelOrder(ctx *fiber.Ctx) error
	GetOrder(ctx *fiber.Ctx) error
}

type orderController struct {
	orderService service.OrderService
}

func (o orderController) GetOrder(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	order, err := o.orderService.GetOrder(id)
	if err != nil {
		log.Printf("error trying to get order %s: %s", id, err.Error())
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(err))
	}
	return HttpResponse(ctx, http.StatusOK, order)
}

func (o orderController) PlaceOrder(ctx *fiber.Ctx) error {
	var request requests.Order
	err := ctx.BodyParser(&request)
	if err != nil {
		log.Printf("error trying to parse order: %s", err.Error())
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(err))
	}

	errOrder := o.orderService.PlaceOrder(request)
	if errOrder != nil {
		log.Printf("error trying to place order: %s", errOrder)
		return HttpResponse(ctx, http.StatusExpectationFailed, HttpErrorMap(errOrder))
	}

	return HttpResponse(ctx, http.StatusOK, HttpOkMap("placed", request.SessionId))
}

func (o orderController) PayForOrder(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := o.orderService.PayedForOrder(id)
	if err != nil {
		log.Printf("error trying to pay for order %s: %s", id, err.Error())
		return HttpResponse(ctx, http.StatusPreconditionFailed, HttpErrorMap(err))
	}
	return HttpResponse(ctx, http.StatusOK, HttpOkMap("ok", id))
}

func (o orderController) CancelOrder(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if err := o.orderService.CancelOrder(id); err != nil {
		log.Printf("error canceling order %s: %s ", id, err)
		return HttpResponse(ctx, http.StatusPreconditionFailed, HttpErrorMap(err))
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"id":     id,
		"status": "ok",
	})
}

func NewOrderController() OrderController {
	return &orderController{
		orderService: service.NewOrderService(),
	}
}
