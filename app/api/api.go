package api

import "ticket-counter/config"

func Start(c *config.Container) {
	Bind(c)
	RegisterEndpoints(c)
	go ServerListen(c)
}
