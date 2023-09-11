package service

import (
	"context"
	"errors"
	"log"
	"strconv"
	"ticket-counter/config"
	"ticket-counter/pkg/concurrent/mutex"
	"ticket-counter/pkg/model"
	"ticket-counter/pkg/support"
)

const (
	AVAILABLE_KEY = "available"
	RESERVED_KEY  = "reserved"

	SOLD_KEY = "sold"

	OPENED_CLOSED_KEY = "open"

	ERROR_CONST = -1
)

type CounterService interface {
	Reserve(key string, quantity int64) (int64, error)
	Sell(key string, quantity int64) (int64, error)
	Open(key string) error
	Close(key string) error
	Release(key string, quantity int64) (int64, error)
	Load(key string, initialQtd int64) error
	Increase(key string, byQtd int64)

	Get(key string) (*model.Lot, error)
}

type counterServiceImpl struct {
	redisClient support.RedisClient
	ctx         context.Context
}

func (c *counterServiceImpl) Get(key string) (*model.Lot, error) {
	var lot model.Lot
	err := c.redisClient.HMValues(key, &lot)
	return &lot, err
}

func (c *counterServiceImpl) lock(key string) (string, error) {
	log.Printf("Locking key %s", key)

	locking := mutex.NewMutex()
	lock, err := locking.Lock(key)
	if err != nil {
		return "", err
	}

	return lock, err

}

func (c *counterServiceImpl) releaseLock(key, token string) (bool, error) {
	log.Printf("releasing lock for key %s", key)
	log.Printf("executing unlock (release lock) for reserve in key %s", key)
	err := mutex.NewMutex().Release(key, token)
	if err != nil {
		return false, err
	}
	return true, nil

}

func (c *counterServiceImpl) Reserve(key string, quantity int64) (int64, error) {

	log.Printf("[BEGIN] Reserve(%s, %d)", key, quantity)
	if token, err := c.lock(key); err != nil {
		log.Printf("error trying to get lock for key %s: %s", key, err.Error())
		return ERROR_CONST, err
	} else {
		log.Printf("getting AVAILABLE count for key %s", key)
		get, err := c.redisClient.HMGet(key, AVAILABLE_KEY)
		if err != nil {
			log.Printf("error getting available count for key %s: %s", key, err.Error())
			return ERROR_CONST, err
		}
		available, _ := strconv.ParseInt(get.(string), 10, 64)
		log.Printf("available count %d for key %s: trying to reserve %d", available, key, quantity)
		if available >= quantity {
			log.Printf("available quantity is greater than required quantity for key %s", key)
			res := c.redisClient.Incr(key, AVAILABLE_KEY, -1*quantity)
			c.redisClient.Incr(key, RESERVED_KEY, quantity)
			log.Printf("%d reserved. Returning quantity: %d", quantity, res)
			_, errRelease := c.releaseLock(key, token)
			if errRelease != nil {
				log.Printf("warn: error trying to release lock for key %s: %s", key, errRelease.Error())
				return res, nil
			}
			return res, nil
		} else {
			log.Printf("not enough tickets available for key %s", key)
			return ERROR_CONST, errors.New("error trying to reserve: not enough tickets available in this lot")
		}

	}

}

func (c *counterServiceImpl) Sell(key string, quantity int64) (int64, error) {
	if token, err := c.lock(key); err != nil {
		return ERROR_CONST, err
	} else {
		defer func(c *counterServiceImpl, key string) {
			_, err := c.releaseLock(key, token)
			if err != nil {
				log.Printf("error trying to release lock: %s", err.Error())
			}
		}(c, key)

		get, err := c.redisClient.HMGet(key, RESERVED_KEY)
		if err != nil {
			return ERROR_CONST, err
		}
		if reserved, err := strconv.ParseInt(get.(string), 10, 64); err != nil {
			return ERROR_CONST, err
		} else {

			if reserved >= quantity {
				res := c.redisClient.Incr(key, RESERVED_KEY, -1*quantity)
				c.redisClient.Incr(key, SOLD_KEY, quantity)

				return res, nil
			} else {
				return ERROR_CONST, errors.New("error trying to reserve: not enough tickets reserved in this lot")
			}
		}
	}

}

func (c *counterServiceImpl) Open(key string) error {
	return c.redisClient.Toggle(key, OPENED_CLOSED_KEY, true)
}

func (c *counterServiceImpl) Close(key string) error {
	return c.redisClient.Toggle(key, OPENED_CLOSED_KEY, false)
}

func (c *counterServiceImpl) Release(key string, quantity int64) (int64, error) {
	if token, err := c.lock(key); err != nil {
		return ERROR_CONST, err
	} else {
		defer func(c *counterServiceImpl, key string) {
			_, err := c.releaseLock(key, token)
			if err != nil {
				log.Printf("error trying to release lock: %s", err.Error())
			}
		}(c, key)

		get, err := c.redisClient.HMGet(key, AVAILABLE_KEY)
		if err != nil {
			return ERROR_CONST, err
		}
		if release, err := strconv.ParseInt(get.(string), 10, 64); err != nil {
			return ERROR_CONST, err
		} else {
			if release >= quantity {
				res := c.redisClient.Incr(key, AVAILABLE_KEY, quantity)
				c.redisClient.Incr(key, RESERVED_KEY, -1*quantity)

				return res, nil
			} else {
				return ERROR_CONST, errors.New("error trying to release: not enough tickets reserved in this lot")
			}
		}
	}

}

func (c *counterServiceImpl) Load(key string, initialQtd int64) error {

	err := c.redisClient.HMSet(key, map[string]interface{}{
		"id":              key,
		AVAILABLE_KEY:     initialQtd,
		RESERVED_KEY:      0,
		SOLD_KEY:          0,
		OPENED_CLOSED_KEY: false,
	})

	return err

}

func (c *counterServiceImpl) Increase(key string, byQtd int64) {
	c.redisClient.Incr(key, AVAILABLE_KEY, byQtd)
}

func NewTicketCounterService() (CounterService, error) {
	return &counterServiceImpl{redisClient: config.NewRedisClient(),
		ctx: context.Background()}, nil
}
