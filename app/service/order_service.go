package service

import (
	"errors"
	"fmt"
	"ticket-counter/app/api/requests"
	"ticket-counter/app/model"
)

type OrderService interface {
	GetOrder(sessionId string) (*requests.Order, error)

	PlaceOrder(order requests.Order) error
	PayedForOrder(orderId string) error
	CancelOrder(orderId string) error
}

type orderService struct {
	counter   CounterService
	orderRepo model.OrderRepository
}

func (o *orderService) GetOrder(sessionId string) (*requests.Order, error) {
	var orderResponse = new(requests.Order)
	order, err := o.orderRepo.GetOrder(sessionId)
	if err != nil {
		return nil, err
	}

	orderResponse.SessionId = order.Id
	items, err := o.orderRepo.GetItems(sessionId)
	if err != nil {
		return nil, err
	}

	for _, y := range items {
		orderResponse.Items = append(orderResponse.Items, requests.Item{
			LotId:    y.Id,
			Quantity: y.Quantity,
		})
	}

	return orderResponse, nil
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
	if o.orderRepo.CheckExists(order.SessionId) {
		return errors.New(fmt.Sprintf("error trying to place order: order already exists: %s", order.SessionId))
	}

	m := model.Order{
		Id:        order.SessionId,
		Timestamp: 1,
		Status:    model.CHECKING_AVAILABILITY,
	}

	if err := o.orderRepo.Save(m, o.toModelItem(order.Items, m.Id, m.Status), int(order.TTL)); err != nil {
		return err
	}

	items, errGetItems := o.orderRepo.GetItems(order.SessionId)
	if errGetItems != nil {
		return errGetItems
	}
	for _, item := range items {
		_, err := o.counter.Reserve(item.Id, int64(item.Quantity))
		if err != nil {
			errUpate := o.orderRepo.UpdateItemKey(item.OrderId, item.Id, model.ORDER_ITEM_STATUS, model.NOT_AVAILABLE)
			if errUpate != nil {
				continue
			}
		} else {
			errUpdate := o.orderRepo.UpdateItemKey(item.OrderId, item.Id, model.ORDER_ITEM_STATUS, model.RESERVED)
			if errUpdate != nil {
				return errUpdate
			}
		}
	}
	if val, errCheck := o.check(order.SessionId); errCheck != nil {
		return errCheck
	} else if val {
		_, err := o.changeStatusOrder(order.SessionId, model.AWAITING_PAYMENT)
		if err != nil {
			return err
		}
	} else {
		return o.CancelOrder(order.SessionId)
	}

	return nil
}

func (o *orderService) changeStatusOrder(orderId, status string) (bool, error) {
	return o.orderRepo.UpdateOrderKey(orderId, model.ORDER_STATUS, status)
}

func (o *orderService) changeStatusOrderItem(orderId, itemId, status string) error {
	return o.orderRepo.UpdateItemKey(orderId, itemId, model.ORDER_ITEM_STATUS, status)
}

func (o *orderService) check(orderId string) (bool, error) {
	items, err := o.orderRepo.GetItems(orderId)
	if err != nil {
		return false, err
	}

	for _, item := range items {
		if item.Status != model.RESERVED {
			return false, errors.New(fmt.Sprintf("order with id %s: item: %s failed reserving", orderId, item.Id))
		}
	}
	return true, nil
}

func (o *orderService) PayedForOrder(orderId string) error {

	if !o.orderRepo.CheckExists(orderId) {
		return errors.New(fmt.Sprintf("error while paying for an order: order with id %s doesn't exists", orderId))
	}

	order, errGetOrder := o.orderRepo.GetOrder(orderId)
	if errGetOrder != nil {
		return errGetOrder
	}

	if order.Status == model.AWAITING_PAYMENT {
		_, err := o.orderRepo.UpdateOrderKey(orderId, "status", model.PAID)
		if err != nil {
			return err
		}
	} else {
		return errors.New(fmt.Sprintf("order %s is not in %s status: %s status is not valid for payment", orderId, model.AWAITING_PAYMENT, order.Status))
	}

	items, errOrderItems := o.orderRepo.GetItems(orderId)
	if errOrderItems != nil {
		return errOrderItems
	}

	for _, item := range items {
		if item.Status == model.RESERVED {
			_, errRelease := o.counter.Sell(item.Id, int64(item.Quantity))
			if errRelease != nil {
				continue
			}
			errUpdate := o.orderRepo.UpdateItemKey(orderId, item.Id, "status", model.SOLD)
			if errUpdate != nil {
				continue
			}
		}
	}
	_, errStatusCancelled := o.orderRepo.UpdateOrderKey(orderId, "status", model.SOLD)

	return errStatusCancelled

}

func (o *orderService) CancelOrder(orderId string) error {

	items, errOrderItems := o.orderRepo.GetItems(orderId)
	if errOrderItems != nil {
		return errOrderItems
	}

	_, err := o.changeStatusOrder(orderId, model.CANCELLING)
	if err != nil {
		return err
	}

	for _, item := range items {
		if item.Status == model.CANCELLED {
			continue
		}

		err := o.cancelOrder(item.Id, item.Quantity, item.Status)
		if err != nil {
			continue
		}

		errUpdate := o.orderRepo.UpdateItemKey(orderId, item.Id, "status", model.CANCELLED)
		if errUpdate != nil {
			continue
		}
	}

	if err = o.orderRepo.DeleteOrder(orderId); err != nil {
		return err
	}

	return o.orderRepo.Delete(orderId)
}

func (o *orderService) cancelOrder(orderId string, quantity int, status string) error {
	if status == model.RESERVED {
		_, err := o.counter.Release(orderId, int64(quantity))
		return err
	}

	if status == model.SOLD {
		_, err := o.counter.CancelPaid(orderId, int64(quantity))
		return err
	}

	return errors.New("not found valid status to cancel")
}

func NewOrderService() OrderService {
	service, err := NewTicketCounterService()
	if err != nil {
		return nil
	}

	return &orderService{
		counter:   service,
		orderRepo: model.NewOrderRepository(),
	}
}
