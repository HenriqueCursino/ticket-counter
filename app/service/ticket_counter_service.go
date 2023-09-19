package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"ticket-counter/app/model"
	"ticket-counter/support"
	"ticket-counter/support/concurrent/mutex"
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
	Open(key string) error
	Close(key string) error
	Release(key string, quantity int64) (int64, error)
	Load(lot model.Lot) error
	Increase(key string, byQtd int64) error

	Get(key string) (*model.Lot, error)
}

type counterServiceImpl struct {
	redisClient db.RedisClient
	ctx         context.Context
}

func (c *counterServiceImpl) Get(key string) (*model.Lot, error) {
	log.Printf("trying to find lot %s", key)
	var lot model.Lot
	err := c.redisClient.HMValues(key, &lot)
	return &lot, err
}

func (c *counterServiceImpl) releaseLock(m mutex.Mutex) (bool, error) {

	err := m.Release()
	if err != nil {
		log.Printf("error trying to release the lock: %s", err.Error())
		return false, err
	}
	return true, nil

}

func (c *counterServiceImpl) exists(key string) bool {
	log.Printf("checking if key %s exists", key)
	return c.redisClient.Exists(key)
}

func (c *counterServiceImpl) Reserve(key string, quantity int64) (int64, error) {

	log.Printf("[BEGIN] Reserve(%s, %d)", key, quantity)
	if !c.exists(key) {
		return ERROR_CONST, errors.New(fmt.Sprintf("counter with key %s does not exists", key))
	}

	locking := mutex.NewMutex(key)

	if err := locking.Lock(); err != nil {
		log.Printf("error trying to get lock for key %s: %s", key, err.Error())
		return ERROR_CONST, err
	} else {
		defer func(locking mutex.Mutex) {
			err := locking.Release()
			if err != nil {
				log.Printf("error trying to release lock: %s", err)
			}
			log.Printf("[END] Reserve(%s, %d)", key, quantity)
		}(locking)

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
			return res, nil
		} else {
			log.Printf("not enough tickets available for key %s", key)
			return ERROR_CONST, errors.New("error trying to reserve: not enough tickets available in this lot")
		}
	}
}

func (c *counterServiceImpl) Sell(key string, quantity int64) (int64, error) {
	m := mutex.NewMutex(key)
	if err := m.Lock(); err != nil {
		return ERROR_CONST, err
	} else {
		defer func(m mutex.Mutex) {
			err := m.Release()
			if err != nil {
				log.Printf("error trying to release lock: %s", err.Error())
			}
		}(m)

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
				log.Printf("error trying to transfer tickets to SOLD: not enough tickets reserved in %s lot", key)
				return ERROR_CONST, errors.New(fmt.Sprintf("error trying to transfer tickets to SOLD: not enough tickets reserved in %s lot", key))
			}
		}
	}

}

func (c *counterServiceImpl) Open(key string) error {
	if !c.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}

	return c.redisClient.Toggle(key, OPENED_CLOSED_KEY, true)
}

func (c *counterServiceImpl) Close(key string) error {
	if !c.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}
	return c.redisClient.Toggle(key, OPENED_CLOSED_KEY, false)
}

func (c *counterServiceImpl) Release(key string, quantity int64) (int64, error) {
	m := mutex.NewMutex(key)
	if err := m.Lock(); err != nil {
		return ERROR_CONST, err
	} else {
		defer func(m mutex.Mutex) {
			err := m.Release()
			if err != nil {
				log.Printf("error trying to release lock: %s", err.Error())
			}
		}(m)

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

func (c *counterServiceImpl) Load(lot model.Lot) error {

	if c.redisClient.Exists(lot.Id) {
		log.Printf("error trying to load lot information: %s lot exists", lot.Id)
		return errors.New(fmt.Sprintf("error trying to load lot data for lot %s: lot exists", lot.Id))
	}

	log.Printf("Loading lot %s with %d", lot.Id, lot.Available)
	err := c.redisClient.HMSet(lot.Id, map[string]interface{}{
		ID:                lot.Id,
		AVAILABLE_KEY:     lot.Available,
		RESERVED_KEY:      lot.Reserved,
		SOLD_KEY:          lot.Sold,
		OPENED_CLOSED_KEY: lot.Open,
		EVENT_ID_KEY:      lot.EventId,
		TICKET_ID_KEY:     lot.TicketId,
		NUMBER_KEY:        lot.Number,
	})

	return err
}

func (c *counterServiceImpl) Increase(key string, byQtd int64) error {
	log.Printf("[BEGIN] Increasing %d to lot %s", byQtd, key)
	if !c.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}
	mx := mutex.New(key)
	if err := mx.Lock(); err != nil {
		return err
	}
	defer func(mx mutex.Mutex) {
		err := mx.Release()
		if err != nil {
			log.Printf("error trying to release lock: %s", err.Error())
		}
		log.Printf("[END] Increasing %d to lot %s", byQtd, key)
	}(mx)
	c.redisClient.Incr(key, AVAILABLE_KEY, byQtd)
	return nil
}

func NewTicketCounterService() (CounterService, error) {
	return &counterServiceImpl{redisClient: support.NewRedisClient(),
		ctx: context.Background()}, nil
}
