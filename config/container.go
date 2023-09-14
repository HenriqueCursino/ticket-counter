package config

import (
	"github.com/gofiber/fiber/v2"
	"log"
)

type Container struct {
	Env *Env

	Fiber       *fiber.App
	Controllers *Controllers
}

func NewContainer() *Container {
	log.Printf("starting container")
	c := new(Container)
	c.Controllers = NewControllers()
	SetFiber(c)
	SetEnv(c)
	return c
}
