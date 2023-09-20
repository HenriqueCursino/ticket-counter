package config

import (
	"fmt"
	"log"
	"os"
	"ticket-counter/support/env"
)

type Env struct {
	RedisHost    string `mapstructure:"REDIS_HOST"`
	RedisPort    string `mapstructure:"REDIS_PORT" validate:"numeric"`
	RedisSSL     string `mapstructure:"REDIS_SSL"`
	RedisCluster string `mapstructure:"REDIS_CLUSTER"`
	ServerPort   string `mapstructure:"SERVER_PORT" validate:"numeric"`
	LogLevel     string `mapstructure:"LOG_LEVEL"`
}

func (e *Env) setDefaults() {
	e.ServerPort = "8080"
	e.LogLevel = "error"
	e.RedisHost = "localhost"
	e.RedisPort = "6379"
}

func SetEnv(c *Container) {
	c.Env = new(Env)
	c.Env.setDefaults()
	err := env.Load(c.Env)
	if err := env.Load(c.Env); err != nil {
		c.Env.LoadByEnvName()
	}

	if err != nil {
		log.Printf("error trying to set environment")
	}
}

func (e *Env) ServerAddr() string {
	return fmt.Sprintf(":%s", e.ServerPort)
}

func (e *Env) LoadByEnvName() {
	e.LogLevel = os.Getenv("LOG_LEVEL")
	e.RedisCluster = os.Getenv("REDIS_CLUSTER")
	e.RedisHost = os.Getenv("REDIS_HOST")
	e.RedisPort = os.Getenv("REDIS_PORT")
	e.ServerPort = os.Getenv("SERVER_PORT")
	e.RedisSSL = os.Getenv("REDIS_SSL")
}
