package service

import (
	"log"
	"ticket-counter/pkg/api/requests"
	"ticket-counter/pkg/model"
	"time"
)

type OrderService interface {
	PlaceOrder(order model.Order) error
	PayedForOrder(orderId string) error
	CancelOrder(orderId string) error
}

type orderService struct {
	counter   CounterService
	orderRepo model.OrderRepository
}

func (o *orderService) toModelItem(items []requests.Item, orderId, status string) []model.OrderItem {
	var resp = make([]model.OrderItem, 0)
	for _, v := range items {
		m := model.OrderItem{
			Id:       v.LotId,
			OrderId:  orderId,
			Quantity: v.Quantity,
			Status:   status,
		}

		resp = append(resp, m)
	}

	return resp
}

func (o *orderService) PlaceOrder(order requests.Order) error {
	m := model.Order{
		Id:        order.SessionId,
		Timestamp: time.Now().UnixNano(),
		Status:    model.CHECKING_AVAILABILITY,
	}

	if err := o.orderRepo.Save(&m, o.toModelItem(order.Items, m.Id, m.Status)); err != nil {
		return err
	}

	log.Printf("trying to reserve tickets...")
	for _, item := range o.orderRepo.GetItems(order.SessionId) {
		_, err := o.counter.Reserve(item.Id, item.Quantity)
		if err != nil {
			errCancel := o.CancelOrder(order.SessionId)
			if errCancel != nil {
				return errCancel
			}
			return err
		} else {
			errUpdate := o.orderRepo.UpdateItemKey(item.OrderId, item.Id, "status", model.RESERVED)
			if errUpdate != nil {
				return errUpdate
			}
		}
	}

	return nil
}

func (o *orderService) PayedForOrder(orderId string) error {
	//TODO implement me
	panic("implement me")
}

func (o *orderService) CancelOrder(orderId string) error {
	//TODO implement me
	panic("implement me")
}
