package service_test

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"log"
	"testing"
	"ticket-counter/app/service"
)

func TestCounterServiceImpl_Load_and_reserve(t *testing.T) {
	s, err := service.NewTicketCounterService()
	assert.Nil(t, err)

	errLoad := s.Load("1234", 30)
	if errLoad != nil {
		log.Printf("Buceta: %s", errLoad.Error())
	}

	errOpen := s.Open("1234")
	assert.Nil(t, errOpen)

	assert.Nil(t, errLoad)
	v, err := s.Get("1234")
	assert.Nil(t, err)
	marshal, errJson := json.Marshal(v)

	assert.Nil(t, errJson)
	log.Printf("----->%s", string(marshal))

	reserve, errReserve := s.Reserve("1234", 2)
	assert.Nil(t, errReserve)

	v, err = s.Get("1234")
	assert.Nil(t, err)
	marshal, errJson = json.Marshal(v)

	assert.Nil(t, errJson)
	log.Printf("After reserved->%s", string(marshal))

	assert.Equal(t, 28, reserve)

	sell, err := s.Sell("1234", 2)

	assert.Nil(t, err)

	assert.Equal(t, 0, sell)

	v, err = s.Get("1234")
	assert.Nil(t, err)
	marshal, errJson = json.Marshal(v)

	assert.Nil(t, errJson)
	log.Printf("After sold->%s", string(marshal))

}
