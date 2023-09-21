package main

import (
	"context"
	"log"
	"ticket-counter/app/api"
	"ticket-counter/app/handlers/processes"
	"ticket-counter/config"

	"github.com/joho/godotenv"
)

func main() {
	log.Printf("starting application")
	godotenv.Load(".env")

	c := config.NewContainer()
	api.Start(c)

	processes.GracefulShutdown(func(ctx context.Context) {
		api.StopServer(c)
	})
}
