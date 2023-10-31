package api

import (
	"log"
	"ticket-counter/config"

	sLogger "gitlab.com/quero2ingressos/services/ingressostools/common/logger"
)

func Start(c *config.Container) {
	engineLog, err := sLogger.New(c.Env.MODE)
	if err != nil {
		log.Fatal(err)
	}

	Bind(c, engineLog)
	RegisterEndpoints(c, engineLog)

	go ServerListen(c)
}
