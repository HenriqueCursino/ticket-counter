package model

import (
	"errors"
	"fmt"
	"strings"
	"ticket-counter/support"
	"ticket-counter/support/db"
	"time"
)

const (
	CANCELLING = "canceling"

	CHECKING_AVAILABILITY = "checking"
	AWAITING_PAYMENT      = "awaiting_payment"

	NOT_AVAILABLE = "not_available"

	CANCELLED = "canceled"

	RESERVED = "reserved"

	PAID = "paid"

	SOLD            = "sold"
	ORDER_ID        = "order_id"
	ORDER_TIMESTAMP = "order_timestamp"
	ORDER_STATUS    = "order_status"

	LOT_ID = "lot_id"

	ORDER_ITEM_QUANTITY = "quantity"

	ORDER_ITEM_STATUS = "status"
)

type Order struct {
	Id        string `redis:"order_id"`
	Timestamp int    `redis:"order_timestamp"`
	Status    string `redis:"order_status"`
}

type OrderItem struct {
	Id       string `redis:"lot_id"`
	OrderId  string `redis:"order_id"`
	Quantity int    `redis:"quantity"`
	Status   string `redis:"status"`
}

type OrderRepository interface {
	Save(order Order, items []OrderItem, expirationTimeInMinutes int) error
	GetItems(orderId string) ([]OrderItem, error)
	GetOrder(orderId string) (*Order, error)
	UpdateItemKey(orderId, itemId, key string, value interface{}) error
	UpdateOrderKey(orderId, key string, value interface{}) (bool, error)
	CheckExists(orderId string) bool
	Delete(orderId string) error
	DeleteOrder(orderId string) error
	CheckExistsItem(key string) bool
}

type orderRepository struct {
	client db.RedisClient
}

func (o *orderRepository) UpdateOrderKey(orderId, key string, value interface{}) (bool, error) {
	return o.client.SetKey(orderId, key, value)
}

func (o *orderRepository) persist(order Order, expirationTime int) error {
	err := o.client.HMSet(order.Id, map[string]interface{}{
		ORDER_ID:        order.Id,
		ORDER_TIMESTAMP: order.Timestamp,
		ORDER_STATUS:    order.Status,
	})

	if err != nil {
		return err
	}

	if expirationTime > 0 {
		_, err = o.client.Expire(order.Id, time.Duration(expirationTime) * time.Minute)
	}

	return err
}

func (o *orderRepository) getOrderItemKey(orderId string) string {
	return strings.Join([]string{"items", orderId}, "-")
}

func (o *orderRepository) persistItems(orderId string, items []OrderItem, expirationTime int) error {
	keySpace := map[string]interface{}{}
	key := o.getOrderItemKey(orderId)
	for _, val := range items {
		keySpace[val.Id] = o.getItemKey(val.OrderId, val.Id)

		err := o.client.HMSet(keySpace[val.Id].(string), map[string]interface{}{
			LOT_ID:              val.Id,
			ORDER_ID:            val.OrderId,
			ORDER_ITEM_QUANTITY: val.Quantity,
			ORDER_ITEM_STATUS:   val.Status,
		})
		if err != nil {
			return err
		}
	}

	err := o.client.HMSet(key, keySpace)
	if err != nil {
		return err
	}

	if expirationTime > 0 {
		expiration := time.Duration(expirationTime) * time.Minute
		if _, err = o.client.Expire(key, expiration); err != nil {
			return err
		}

		for _, val := range items {
			if _, err := o.client.Expire(keySpace[val.Id].(string), expiration); err != nil {
				return err
			}
		}
	}

	return nil
}

func (o *orderRepository) getItemKey(orderId, itemId string) string {
	return strings.Join([]string{orderId, itemId}, "-")
}

func (o *orderRepository) Save(order Order, items []OrderItem, expirationTimeInMinutes int) error {
	err := o.persist(order, expirationTimeInMinutes)
	if err != nil {
		return err
	}
	errPersistItems := o.persistItems(order.Id, items, expirationTimeInMinutes)
	if errPersistItems != nil {
		return errPersistItems
	}

	return nil
}

func (o *orderRepository) GetItems(orderId string) ([]OrderItem, error) {

	keySpace, err := o.client.HGetAll(o.getOrderItemKey(orderId))
	if err != nil {
		return nil, err
	}
	resp := make([]OrderItem, 0)

	for _, v := range keySpace {
		var m OrderItem
		err := o.client.HMValues(v, &m)
		if err != nil {
			return nil, err
		}
		resp = append(resp, m)
	}

	if len(resp) == 0 {
		return nil, errors.New(fmt.Sprintf("order not exists %s", orderId))
	}

	return resp, nil

}

func (o *orderRepository) GetOrder(orderId string) (*Order, error) {
	var order Order
	err := o.client.HMValues(orderId, &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (o *orderRepository) UpdateItemKey(orderId, itemId, key string, value interface{}) error {
	_, err := o.client.SetKey(o.getItemKey(orderId, itemId), key, value)
	return err
}

func (o *orderRepository) CheckExists(key string) bool {
	return o.client.Exists(key)
}

func (o *orderRepository) CheckExistsItem(key string) bool {
	orderItem, err := o.GetItems(key)
	return err == nil && len(orderItem) > 0
}

func (o *orderRepository) Delete(orderId string) error {
	return o.client.Delete(orderId)
}

func (o *orderRepository) DeleteOrder(orderId string) error {
	return o.client.Delete(o.getOrderItemKey(orderId))
}

func NewOrderRepository() OrderRepository {
	return &orderRepository{
		client: support.NewRedisClient(),
	}
}
