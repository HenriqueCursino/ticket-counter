package controllers

import "github.com/gofiber/fiber/v2"

type LotsController interface {
	Load(ctx *fiber.Ctx) error
	GetLot(ctx *fiber.Ctx) error
	OpenLot(ctx *fiber.Ctx) error
	CloseLot(ctx *fiber.Ctx) error
}
