package service

import (
	"context"
	"errors"
	"fmt"
	"ticket-counter/app/model"
	"ticket-counter/support"
	"ticket-counter/support/db"
	"time"
)

type LotService interface {
	Load(lot model.Lot, ttlMinutes int) error
	Increase(key string, byQtd int64) error
	Get(key string) (*model.Lot, error)
	Open(key string) error
	Close(key string) error
	Delete(key string) error
}

type lotService struct {
	redisClient db.RedisClient
	ctx         context.Context
}

func (l *lotService) Load(lot model.Lot, ttlMinutes int) error {
	if l.redisClient.Exists(lot.Id) {
		return fmt.Errorf("error trying to load lot data for lot %s: lot exists", lot.Id)
	}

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

	if err != nil {
		return err
	}

	if ttlMinutes > 0 {
		_, err = l.redisClient.Expire(lot.Id, time.Duration(ttlMinutes) * time.Minute)
	}

	return err
}

func (l *lotService) Increase(key string, byQtd int64) error {
	if !l.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}

	l.redisClient.Incr(key, AVAILABLE_KEY, byQtd)
	return nil
}

func (l *lotService) Get(key string) (*model.Lot, error) {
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

func (l *lotService) Delete(key string) error {
	if !l.redisClient.Exists(key) {
		return errors.New(fmt.Sprintf("lot with id %s doesn't exists", key))
	}

	return l.redisClient.Delete(key)
}

func NewLotService() (LotService, error) {
	return &lotService{
		redisClient: support.NewRedisClient(),
		ctx:         context.Background(),
	}, nil
}
