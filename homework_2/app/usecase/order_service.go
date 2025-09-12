package app

import (
	"bis_system_architecture/ddd/store/app"
	entity "bis_system_architecture/ddd/store/domain/order"
	valueobject_money "bis_system_architecture/ddd/store/domain/value_object/money"

	"fmt"
)

type OrderConfig func(os *OrderService) error

type OrderService struct {
	noty  app.Notifier
	order *entity.Order
}

func NewOrderService(n app.Notifier, o *entity.Order) (*OrderService, error) {
	return &OrderService{noty: n, order: o}, nil
}

func (s *OrderService) PayOrder() error {
	if err := s.order.Pay(); err != nil {
		return fmt.Errorf("err while paying: %w", err)
	}
	return nil
}

func (s *OrderService) ApplyDiscount(d float64) error {
	if err := s.order.SetyDiscount(d); err != nil {
		return fmt.Errorf("err set order discount: %w", err)
	}
	return nil
}
func (s *OrderService) ApplyTaxRate(tax float64) error {
	if err := s.order.SetTaxRate(tax); err != nil {
		return fmt.Errorf("err order set tax: %w", err)
	}
	return nil
}
func (s *OrderService) Total() (valueobject_money.Money, error) {
	money, err := s.order.Total()
	if err != nil {
		zero, _ := valueobject_money.NewMoney(0, "")
		return zero, fmt.Errorf("err computing order total: %w", err)
	}
	return money, nil
}
