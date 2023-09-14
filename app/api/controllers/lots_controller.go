package controllers

import (
	"github.com/gofiber/fiber/v2"
	"net/http"
	"ticket-counter/pkg/api/requests"
	"ticket-counter/pkg/service"
)

type LotsController interface {
	Load(ctx *fiber.Ctx) error
	GetLot(ctx *fiber.Ctx) error
	OpenLot(ctx *fiber.Ctx) error
	CloseLot(ctx *fiber.Ctx) error
}

type lotsController struct {
	lotService service.CounterService
}

func (l *lotsController) Load(ctx *fiber.Ctx) error {
	var req requests.LoadLot
	ctx.BodyParser(&req)
	err := l.lotService.Load(req.Id, req.Quantity)
	if err != nil {
		return err
	}
	lot, errGet := l.lotService.Get(req.Id)
	if errGet != nil {
		return errGet
	}
	return ctx.Status(http.StatusOK).JSON(lot)

}

func (l *lotsController) GetLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	lot, errGet := l.lotService.Get(id)
	if errGet != nil {
		return errGet
	}
	return ctx.Status(http.StatusOK).JSON(lot)

}

func (l *lotsController) OpenLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := l.lotService.Open(id)
	if err != nil {
		return err
	}

	return l.GetLot(ctx)

}

func (l *lotsController) CloseLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := l.lotService.Close(id)

	if err != nil {
		return err
	}
	return l.GetLot(ctx)
}

func NewLotsController() LotsController {
	counterService, err := service.NewTicketCounterService()
	if err != nil {
		return nil
	}
	return &lotsController{lotService: counterService}
}
