package service

import (
	"errors"
	"fmt"
	"log"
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

	log.Printf("[BEGIN] placing order %s", order.SessionId)

	if o.orderRepo.CheckExists(order.SessionId) {
		return errors.New("error trying to place order: order already exists")
	}

	m := model.Order{
		Id:        order.SessionId,
		Timestamp: 1,
		Status:    model.CHECKING_AVAILABILITY,
	}

	if err := o.orderRepo.Save(m, o.toModelItem(order.Items, m.Id, m.Status)); err != nil {
		log.Printf("error tryng to persist order: %s with %d items", m.Id, len(order.Items))
		return err
	}

	log.Printf("trying to reserve tickets...")
	items, errGetItems := o.orderRepo.GetItems(order.SessionId)
	if errGetItems != nil {
		return errGetItems
	}
	for _, item := range items {
		log.Printf("reserving %d tickets from lot %s for order %s", item.Quantity, item.Id, item.OrderId)
		_, err := o.counter.Reserve(item.Id, int64(item.Quantity))
		if err != nil {
			errUpate := o.orderRepo.UpdateItemKey(item.OrderId, item.Id, model.ORDER_ITEM_STATUS, model.NOT_AVAILABLE)
			if errUpate != nil {
				log.Printf("error updating status to %s for item %s and order %s", model.NOT_AVAILABLE, item.Id, item.OrderId)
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
		log.Printf("error reserving tickets for order %s", order.SessionId)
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
			log.Printf("item check not in status RESERVED: %s status found", item.Status)
			return false, errors.New(fmt.Sprintf("order with id %s: item: %s failed reserving", orderId, item.Id))
		}
	}
	return true, nil
}

func (o *orderService) PayedForOrder(orderId string) error {
	log.Printf("[BEGIN] paid order %s", orderId)

	if !o.orderRepo.CheckExists(orderId) {
		log.Printf("error while paying for an order: order with id %s doesn't exists", orderId)
		return errors.New(fmt.Sprintf("error while paying for an order: order with id %s doesn't exists", orderId))
	}

	order, errGetOrder := o.orderRepo.GetOrder(orderId)
	if errGetOrder != nil {
		log.Printf("error trying to get order %s: %s", orderId, errGetOrder.Error())
		return errGetOrder
	}

	if order.Status == model.AWAITING_PAYMENT {
		log.Printf("setting status to PAID")
		_, err := o.orderRepo.UpdateOrderKey(orderId, "status", model.PAID)
		if err != nil {
			log.Printf("error trying to set status to %s for order %s", model.PAID, orderId)
			return err
		}
	} else {
		log.Printf("order %s is not in %s status: %s status is not valid for payment", orderId, model.AWAITING_PAYMENT, order.Status)
		return errors.New(fmt.Sprintf("order %s is not in %s status: %s status is not valid for payment", orderId, model.AWAITING_PAYMENT, order.Status))
	}

	items, errOrderItems := o.orderRepo.GetItems(orderId)
	if errOrderItems != nil {
		return errOrderItems
	}

	for _, item := range items {
		if item.Status == model.RESERVED {
			log.Printf("selling %d tickets for lot %s", item.Quantity, item.Id)
			_, errRelease := o.counter.Sell(item.Id, int64(item.Quantity))
			if errRelease != nil {
				log.Printf("error trying to release %d tickets for %s lot", item.Quantity, item.Id)
				continue
			}
			errUpdate := o.orderRepo.UpdateItemKey(orderId, item.Id, "status", model.SOLD)
			if errUpdate != nil {
				log.Printf("error trying to update %d tickets for %s lot: status %s", item.Quantity, item.Id, model.SOLD)
				continue
			}
		}
	}
	_, errStatusCancelled := o.orderRepo.UpdateOrderKey(orderId, "status", model.SOLD)

	return errStatusCancelled

}

func (o *orderService) CancelOrder(orderId string) error {
	log.Printf("[BEGIN] canceling order %s", orderId)

	if !o.orderRepo.CheckExistsItem(orderId) {
		log.Printf("error trying to cancel an order: order with id %s doesn't exists", orderId)
		return errors.New(fmt.Sprintf("error trying to cancel an order: order with id %s doesn't exists", orderId))
	}

	log.Printf("setting status to CANCELLED")
	_, err := o.changeStatusOrder(orderId, model.CANCELLING)
	if err != nil {
		return err
	}

	items, errOrderItems := o.orderRepo.GetItems(orderId)
	if errOrderItems != nil {
		return errOrderItems
	}

	for _, item := range items {
		if item.Status == model.CANCELLED {
			log.Printf("this item is already cancelled %s %s", item.OrderId, item.Id)
			continue
		}

		log.Printf("releasing %d tickets for lot %s", item.Quantity, item.Id)
		err := o.cancelOrder(item.Id, item.Quantity, item.Status)
		if err != nil {
			log.Printf("error trying to release %d tickets for %s lot", item.Quantity, item.Id)
			continue
		}

		errUpdate := o.orderRepo.UpdateItemKey(orderId, item.Id, "status", model.CANCELLED)
		if errUpdate != nil {
			log.Printf("error trying to update %d tickets for %s lot: status %s", item.Quantity, item.Id, model.CANCELLED)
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
		log.Printf("error creating counter service: %s", err.Error())
		return nil
	}

	return &orderService{
		counter:   service,
		orderRepo: model.NewOrderRepository(),
	}
}
