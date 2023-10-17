package main

import (
	"context"
	"log"
	"ticket-counter/app/api"
	"ticket-counter/app/handlers/processes"
	"ticket-counter/config"

	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"

	"github.com/joho/godotenv"
)

func main() {
	log.Printf("starting application")
	godotenv.Load(".env")

	c := config.NewContainer()

	tracer.Start()
	api.Start(c)

	processes.GracefulShutdown(func(ctx context.Context) {
		api.StopServer(c)
		tracer.Stop()
	})
}
