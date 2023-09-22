package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"ticket-counter/app/model"
	"ticket-counter/support"
	"ticket-counter/support/concurrent/mutex"
	"ticket-counter/support/db"
)

type LotService interface {
	Load(lot model.Lot) error
	Increase(key string, byQtd int64) error
	Get(key string) (*model.Lot, error)
	Open(key string) error
	Close(key string) error
}

type lotService struct {
	redisClient db.RedisClient
	ctx         context.Context
}

func (l *lotService) Load(lot model.Lot) error {
	if l.redisClient.Exists(lot.Id) {
		log.Printf("error trying to load lot information: %s lot exists", lot.Id)
		return errors.New(fmt.Sprintf("error trying to load lot data for lot %s: lot exists", lot.Id))
	}

	log.Printf("Loading lot %s with %d", lot.Id, lot.Available)
	err := l.redisClient.HMSet(lot.Id, map[string]interface{}{
		ID:                lot.Id,
		AVAILABLE_KEY:     lot.Available,
		RESERVED_KEY:      lot.Reserved,
		SOLD_KEY:          lot.Sold,
		OPENED_CLOSED_KEY: lot.Open,
		EVENT_ID_KEY:      lot.EventId,
		SECTION_ID_KEY:    lot.SectionId,
		TICKET_ID_KEY:     lot.TicketId,
		NUMBER_KEY:        lot.Number,
	})

	return err
}

func (l *lotService) Increase(key string, byQtd int64) error {
	log.Printf("[BEGIN] Increasing %d to lot %s", byQtd, key)
	if !l.redisClient.Exists(key) {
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
	l.redisClient.Incr(key, AVAILABLE_KEY, byQtd)
	return nil
}

func (l *lotService) Get(key string) (*model.Lot, error) {
	log.Printf("trying to find lot:  %s", key)
	var lot model.Lot
	err := l.redisClient.HMValues(key, &lot)
	return &lot, err
}

func (l *lotService) Open(key string) error {
	if !l.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}

	return l.redisClient.Toggle(key, OPENED_CLOSED_KEY, true)
}

func (l *lotService) Close(key string) error {
	if !l.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}
	return l.redisClient.Toggle(key, OPENED_CLOSED_KEY, false)
}

func NewLotService() (LotService, error) {
	return &lotService{
		redisClient: support.NewRedisClient(),
		ctx:         context.Background(),
	}, nil
}
