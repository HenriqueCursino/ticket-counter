package model

import (
	"strings"
	"ticket-counter/pkg/support"
	support2 "ticket-counter/support"
)

const (
	CANCELLING = "canceling"

	CHECKING_AVAILABILITY = "checking"
	AWAITING_PAYMENT      = "awaiting_payment"

	NOT_AVAILABLE = "not_available"

	CANCELLED = "canceled"

	RESERVED = "reserved"

	PAID = "paid"

	SOLD = "sold"
)

type Order struct {
	Id        string `json:"id" redis:"id"`
	Timestamp int64  `json:"timestamp" redis:"timestamp"`
	Status    string `json:"status" redis:"status"`
}

type OrderItem struct {
	Id       string `json:"id" redis:"id"`
	OrderId  string `json:"orderId" redis:"orderId"`
	Quantity int64  `json:"quantity" redis:"quantity"`
	Status   string `json:"status" redis:"status"`
}

type OrderItemKey struct {
	OrderId string `json:"orderId" redis:"orderId"`
	ItemId  string `json:"itemId" redis:"itemId"`
}

type OrderRepository interface {
	Save(order *Order, items []OrderItem) error
	GetItems(orderId string) ([]OrderItem, error)
	GetOrder(orderId string) (*Order, error)
	GetItem(orderId, itemId string) (*OrderItem, error)
	UpdateItemKey(orderId, itemId, key string, value interface{}) error

	UpdateOrderKey(orderId, key string, value interface{}) (bool, error)
}

type orderRepository struct {
	client support.RedisClient
}

func (o *orderRepository) UpdateOrderKey(orderId, key string, value interface{}) (bool, error) {
	return o.client.SetKey(orderId, key, value)
}

func (o *orderRepository) persist(order *Order) error {
	if err := o.client.HSet(order.Id, order); err != nil {
		return err
	}
	return nil
}

func (o *orderRepository) getOrderItemKey(orderId string) string {
	return strings.Join([]string{"items", orderId}, "-")
}

func (o *orderRepository) persistItems(orderId string, items []OrderItem) error {

	keySpace := map[string]interface{}{}
	key := o.getOrderItemKey(orderId)
	for _, val := range items {
		keySpace[val.Id] = o.getItemKey(val.OrderId, val.Id)
		err := o.client.HSet(keySpace[val.Id].(string), val)
		if err != nil {
			return err
		}
	}
	err := o.client.HMSet(key, keySpace)
	if err != nil {
		return err
	}

	return nil
}

func (o *orderRepository) getItemKey(orderId, itemId string) string {
	return strings.Join([]string{orderId, itemId}, "-")
}

func (o *orderRepository) Save(order *Order, items []OrderItem) error {
	err := o.persist(order)
	if err != nil {
		return err
	}
	errPersistItems := o.persistItems(order.Id, items)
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

func (o *orderRepository) GetItem(orderId, itemId string) (*OrderItem, error) {
	var m OrderItem
	err := o.client.HMValues(o.getItemKey(orderId, itemId), &m)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (o *orderRepository) UpdateItemKey(orderId, itemId, key string, value interface{}) error {
	_, err := o.client.SetKey(o.getItemKey(orderId, itemId), key, value)
	return err

}

func NewOrderRepository() OrderRepository {
	return &orderRepository{
		client: support2.NewRedisClient(),
	}
}
