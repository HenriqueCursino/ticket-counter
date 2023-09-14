package main

import (
	"context"
	"log"
	"ticket-counter/app/api"
	"ticket-counter/app/handlers/processes"
	"ticket-counter/config"
)

func main() {
	log.Printf("starting application")
	c := config.NewContainer()
	api.Start(c)

	processes.GracefulShutdown(func(ctx context.Context) {
		api.StopServer(c)
	})
}
