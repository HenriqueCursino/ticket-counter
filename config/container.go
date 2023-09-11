package config

import "github.com/gofiber/fiber/v2"

type Container struct {
	Env *Env

	Fiber       *fiber.App
	Controllers *Controllers
}

func NewContainer() *Container {
	c := new(Container)

	return c
}
