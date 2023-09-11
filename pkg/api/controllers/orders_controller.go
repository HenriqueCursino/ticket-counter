package controllers

import "github.com/gofiber/fiber/v2"

type OrderController interface {
	PlaceOrder(ctx *fiber.Ctx) error
	PayForOrder(ctx *fiber.Ctx) error
	CancelOrder(ctx *fiber.Ctx) error
}

type orderController struct {
}

func (o orderController) PlaceOrder(ctx *fiber.Ctx) error {
	//TODO implement me
	panic("implement me")
}

func (o orderController) PayForOrder(ctx *fiber.Ctx) error {
	//TODO implement me
	panic("implement me")
}

func (o orderController) CancelOrder(ctx *fiber.Ctx) error {
	//TODO implement me
	panic("implement me")
}
