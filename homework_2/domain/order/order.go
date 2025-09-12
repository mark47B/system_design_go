package entity

import (
	valueobject_item "bis_system_architecture/ddd/store/domain/value_object/item"
	valueobject_money "bis_system_architecture/ddd/store/domain/value_object/money"

	"errors"
	"fmt"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusShipped OrderStatus = "shipped"
	OrderStatusPaid    OrderStatus = "paid"
	OrderStatusPending OrderStatus = "pending"
)

type OrderID uuid.UUID

// Агрегат, entity
type Order struct {
	id       OrderID
	items    []valueobject_item.Item
	status   OrderStatus
	currency string
	discount float64
	taxRate  float64
}

func NewOrder(currency string, discount float64, taxRate float64) (*Order, error) {
	if discount < 0 || discount > 1 {
		return nil, errors.New("discount must be between 0 and 1")
	}
	if taxRate < 0 || taxRate > 1 {
		return nil, errors.New("tax rate must be between 0 and 1")
	}
	newUUID, _ := uuid.NewUUID()

	return &Order{
		id:       OrderID(newUUID),
		currency: currency,
		items:    make([]valueobject_item.Item, 0),
		discount: discount,
		taxRate:  taxRate,
	}, nil
}

func (o *Order) AddItem(item valueobject_item.Item) error {
	if o.status == OrderStatusPaid || o.status == OrderStatusShipped {
		return errors.New("add item to paid/shipped order")
	}
	if o.currency != item.Price().Currency() {
		return errors.New("currency mismatch")
	}
	for pos, it := range o.items {
		if it.ProductID() == item.ProductID() {
			o.items[pos].Add(item.Count())
			return nil
		}
	}
	o.items = append(o.items, item)
	return nil
}

func (o *Order) DelItem(del_uuid uuid.UUID) error {
	for pos, item := range o.items {
		if item.ProductID() == valueobject_item.ProductID(del_uuid) {
			o.items = append(o.items[:pos], o.items[pos+1:]...)
			return nil
		}
	}
	return fmt.Errorf("does not exist item with uuid: %s", &del_uuid)
}

func (o *Order) Pay() error {
	if len(o.items) == 0 {
		return errors.New("pay for empty order")
	}

	if o.status == OrderStatusPaid {
		return errors.New("order already pied")
	}
	o.status = OrderStatusPaid
	return nil
}

func (o *Order) SetyDiscount(discount float64) error {
	if discount < 0 || discount > 1 {
		return errors.New("discount must be 0..1")
	}
	o.discount = discount
	return nil
}

func (o *Order) SetTaxRate(taxRate float64) error {
	if taxRate < 0 || taxRate > 1 {
		return errors.New("tax must be 0..1")
	}
	o.taxRate = taxRate
	return nil
}

func (o *Order) Items() []valueobject_item.Item {
	return o.items
}

func (o *Order) Total() (valueobject_money.Money, error) {
	zero, _ := valueobject_money.NewMoney(0, "")

	if len(o.items) == 0 {
		return zero, nil
	}
	total := zero
	for _, i := range o.items {
		var err error
		total, err = total.Add(i.Total())
		if err != nil {
			return zero, err
		}
	}

	if o.discount > 0 {
		d := total.MultiplyPercent(o.discount)
		total = total.Substract(d.Amount())
	}
	if o.taxRate > 0 {
		tax := total.MultiplyPercent(o.taxRate)
		total, _ = total.Add(tax)
	}
	return total, nil
}
