package controllers

import (
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"log"
	"net/http"
	"ticket-counter/app/api/requests"
	"ticket-counter/app/service"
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

	errReq := ctx.BodyParser(&req)
	log.Printf("received request with id %s and %d quantity to load lot", req.Id, req.Quantity)
	if errReq != nil {
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(errReq))
	}

	err := l.lotService.Load(req.Id, req.Quantity)
	if err != nil {
		return HttpResponse(ctx, http.StatusPreconditionFailed, HttpErrorMap(err))
	}
	lot, errGet := l.lotService.Get(req.Id)
	if errGet != nil {
		return HttpResponse(ctx, http.StatusExpectationFailed, HttpErrorMap(errGet))
	}
	return ctx.Status(http.StatusOK).JSON(lot)

}

func (l *lotsController) GetLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	lot, errGet := l.lotService.Get(id)
	if errGet != nil {
		log.Printf("error trying to get lot with id %s: %s. returning not found", id, errGet.Error())
		return HttpResponse(ctx, http.StatusNotFound, HttpErrorMap(errors.New(fmt.Sprintf("lot %s not found", id))))
	}
	return HttpResponse(ctx, http.StatusOK, lot)
}

func (l *lotsController) OpenLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := l.lotService.Open(id)
	if err != nil {
		return HttpResponse(ctx, http.StatusPreconditionFailed, HttpErrorMap(err))
	}

	return l.GetLot(ctx)

}

func (l *lotsController) CloseLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := l.lotService.Close(id)

	if err != nil {
		return HttpResponse(ctx, http.StatusPreconditionFailed, HttpErrorMap(err))
	}
	return l.GetLot(ctx)
}

func NewLotsController() LotsController {
	counterService, err := service.NewTicketCounterService()
	if err != nil {
		log.Printf("error creating counter service for lots controller: %s", err.Error())
		return nil
	}
	return &lotsController{lotService: counterService}
}
