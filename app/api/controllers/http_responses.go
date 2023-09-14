package controllers

import (
	"github.com/gofiber/fiber/v2"
)

func HttpOkMap(status, id string) fiber.Map {
	return fiber.Map{
		"id":     id,
		"status": status,
	}
}

func HttpResponse[T any](ctx *fiber.Ctx, status int, data T) error {
	return ctx.Status(status).JSON(data)
}

func HttpErrorMap(err error) fiber.Map {
	return fiber.Map{
		"error": err.Error(),
	}
}
