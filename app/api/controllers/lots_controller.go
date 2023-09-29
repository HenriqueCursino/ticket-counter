package controllers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"ticket-counter/app/api/requests"
	"ticket-counter/app/model"
	"ticket-counter/app/service"
	"ticket-counter/support/validator"

	"github.com/gofiber/fiber/v2"
)

type LotsController interface {
	Load(ctx *fiber.Ctx) error
	GetLot(ctx *fiber.Ctx) error
	OpenLot(ctx *fiber.Ctx) error
	CloseLot(ctx *fiber.Ctx) error
	Increase(ctx *fiber.Ctx) error
	DeleteLot(ctx *fiber.Ctx) error
}

type lotsController struct {
	lotService service.LotService
}

func (l *lotsController) Increase(ctx *fiber.Ctx) error {
	var req requests.IncreaseLot
	err := ctx.BodyParser(&req)
	if err != nil {
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(err))
	}

	if errValidation := validator.Validate(req); errValidation != nil {
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(errValidation))
	}

	errIncrease := l.lotService.Increase(req.Id, req.Quantity)
	if errIncrease != nil {
		return HttpResponse(ctx, http.StatusConflict, HttpErrorMap(errIncrease))
	}

	return HttpResponse(ctx, http.StatusOK, HttpOkMap("ok", req.Id))

}

func (l *lotsController) DeleteLot(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := l.lotService.Delete(id)
	if err != nil {
		log.Printf("error trying to get lot with id %s: %s. returning not found", id, err.Error())

		return HttpResponse(ctx, http.StatusNotFound, HttpErrorMap(errors.New(fmt.Sprintf("lot %s not found", id))))
	}

	ctx.Status(http.StatusAccepted)
	return nil

}

func (l *lotsController) Load(ctx *fiber.Ctx) error {
	var req requests.LoadLotRequest

	errReq := ctx.BodyParser(&req)
	log.Printf("received request with id %s and %d quantity to load lot", req.Id, req.Quantity)
	if errReq != nil {
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(errReq))
	}

	if errValidation := validator.Validate(req); errValidation != nil {
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(errValidation))
	}

	log.Printf("loading request into model...")
	lotModel, errConverse := model.FromLoadLotRequest(req)
	if errConverse != nil {
		return HttpResponse(ctx, http.StatusBadRequest, HttpErrorMap(errConverse))
	}

	err := l.lotService.Load(*lotModel)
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
	counterService, err := service.NewLotService()
	if err != nil {
		log.Printf("error creating counter service for lots controller: %s", err.Error())
		return nil
	}
	return &lotsController{lotService: counterService}
}
