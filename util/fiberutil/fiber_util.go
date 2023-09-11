package fiberutil

import (
	"errors"
	"log"
	"net/http"
	"ticket-counter/pkg/handlers/xerrors"

	"github.com/gofiber/fiber/v2"
)

func Data(data any) fiber.Map {
	return fiber.Map{
		"data": data,
	}
}

func Error(err error) fiber.Map {
	return fiber.Map{
		"error": err,
	}
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	var assignedError xerrors.Error
	if ok := errors.As(err, &assignedError); ok {
		return c.Status(xerrors.StatusCode(assignedError)).JSON(Error(assignedError))
	}

	log.Printf("caught error on request: %#+v", assignedError)

	return c.SendStatus(http.StatusInternalServerError)
}
