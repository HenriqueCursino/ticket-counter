package service

import (
	"context"
	"errors"
	"fmt"
	"ticket-counter/app/model"
	"ticket-counter/support"
	"ticket-counter/support/db"
)

const (
	AVAILABLE_KEY = "available"
	RESERVED_KEY  = "reserved"

	SOLD_KEY = "sold"

	OPENED_CLOSED_KEY = "open"

	TICKET_ID_KEY = "ticketId"

	EVENT_ID_KEY = "eventId"

	SECTION_ID_KEY = "sectionId"

	NUMBER_KEY = "number"

	ID = "id"

	ERROR_CONST = -1
)

type CounterService interface {
	Reserve(key string, quantity int64) (int64, error)
	Sell(key string, quantity int64) (int64, error)
	Release(key string, quantity int64) (int64, error)
	CancelPaid(key string, quantity int64) (int64, error)
}

type counterServiceImpl struct {
	redisClient db.RedisClient
	ctx         context.Context
}

func (c *counterServiceImpl) exists(key string) bool {
	return c.redisClient.Exists(key)
}

func (c *counterServiceImpl) Reserve(key string, quantity int64) (int64, error) {
	if !c.exists(key) {
		return ERROR_CONST, errors.New(fmt.Sprintf("counter with key %s does not exists", key))
	}

	res := c.redisClient.Incr(key, AVAILABLE_KEY, -1*quantity)
	c.redisClient.Incr(key, RESERVED_KEY, quantity)
	if res >= 0 {
		return res, nil
	} else {
		c.redisClient.Incr(key, AVAILABLE_KEY, quantity)
		c.redisClient.Incr(key, RESERVED_KEY, -1*quantity)
		return ERROR_CONST, errors.New("error trying to reserve: not enough tickets available in this lot")
	}
}

func (c *counterServiceImpl) Sell(key string, quantity int64) (int64, error) {
	if !c.exists(key) {
		return ERROR_CONST, errors.New(fmt.Sprintf("counter with key %s does not exists", key))
	}

	res := c.redisClient.Incr(key, RESERVED_KEY, -1*quantity)
	c.redisClient.Incr(key, SOLD_KEY, quantity)

	if res >= 0 {
		return res, nil
	} else {
		c.redisClient.Incr(key, RESERVED_KEY, quantity)
		c.redisClient.Incr(key, SOLD_KEY, -1*quantity)
		return ERROR_CONST, errors.New(fmt.Sprintf("error trying to transfer tickets to SOLD: not enough tickets reserved in %s lot", key))
	}
}

func (c *counterServiceImpl) Release(key string, quantity int64) (int64, error) {
	return c.cancel(key, quantity, model.RESERVED)
}

func (c *counterServiceImpl) CancelPaid(key string, quantity int64) (int64, error) {
	return c.cancel(key, quantity, model.SOLD)
}

func (c *counterServiceImpl) cancel(key string, quantity int64, status string) (int64, error) {
	if !c.exists(key) {
		return ERROR_CONST, errors.New(fmt.Sprintf("counter with key %s does not exists", key))
	}
	res := c.redisClient.Incr(key, AVAILABLE_KEY, quantity)
	v := c.redisClient.Incr(key, status, -1*quantity)
	if v >= 0 {
		return res, nil
	} else {
		c.redisClient.Incr(key, AVAILABLE_KEY, -1*quantity)
		c.redisClient.Incr(key, status, quantity)
		return ERROR_CONST, errors.New("error trying to release: not enough tickets reserved in this lot")
	}
}

func NewTicketCounterService() (CounterService, error) {
	return &counterServiceImpl{redisClient: support.NewRedisClient(),
		ctx: context.Background()}, nil
}
