package config

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

type Container struct {
	Env *Env

	Fiber       *fiber.App
	Controllers *Controllers
}

func NewContainer() *Container {
	log.Printf("starting container")
	c := new(Container)
	SetEnv(c)
	SetFiber(c)

	c.Controllers = NewControllers()
	return c
}
