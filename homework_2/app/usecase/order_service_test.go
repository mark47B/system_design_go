package app_test

import (
	"testing"

	apppkg "bis_system_architecture/ddd/store/app/usecase"
	entity "bis_system_architecture/ddd/store/domain/order"
	voitem "bis_system_architecture/ddd/store/domain/value_object/item"
	valueobject_money "bis_system_architecture/ddd/store/domain/value_object/money"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type DummyNotifier struct{}

func (d *DummyNotifier) Send(to, subject, body string) error {
	return nil
}

func mustMoney(amount int64, currency string) valueobject_money.Money {
	m, _ := valueobject_money.NewMoney(amount, currency)
	return m
}

func mustItem(productID uuid.UUID, count int, price valueobject_money.Money) voitem.Item {
	it, _ := voitem.NewItem(voitem.ProductID(productID), count, price)
	return it
}

func TestOrderService_PayOrder(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)
	order.AddItem(mustItem(uuid.New(), 1, mustMoney(100, "USD")))
	noty := &DummyNotifier{}
	service, _ := apppkg.NewOrderService(noty, order)

	err := service.PayOrder()
	require.NoError(t, err)

	err = service.PayOrder()
	require.Error(t, err)
}

func TestOrderService_ApplyDiscount(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)
	noty := &DummyNotifier{}
	service, _ := apppkg.NewOrderService(noty, order)

	err := service.ApplyDiscount(0.2)
	require.NoError(t, err)

	err = service.ApplyDiscount(1.5)
	require.Error(t, err)

	err = service.ApplyDiscount(-0.5)
	require.Error(t, err)
}

func TestOrderService_ApplyTaxRate(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)
	noty := &DummyNotifier{}
	service, _ := apppkg.NewOrderService(noty, order)

	err := service.ApplyTaxRate(0.15)
	require.NoError(t, err)

	err = service.ApplyTaxRate(2)
	require.Error(t, err)

	err = service.ApplyTaxRate(-0.2)
	require.Error(t, err)
}

func TestOrderService_Total(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)
	noty := &DummyNotifier{}
	service, _ := apppkg.NewOrderService(noty, order)

	total, err := service.Total()
	require.NoError(t, err)
	require.Equal(t, int64(0), total.Amount())

	item := mustItem(uuid.New(), 2, mustMoney(50, "USD"))
	order.AddItem(item)

	total, err = service.Total()
	require.NoError(t, err)
	require.Equal(t, int64(100), total.Amount())

	order.SetyDiscount(0.1) // 10%
	order.SetTaxRate(0.2)   // 20%

	total, err = service.Total()
	require.NoError(t, err)
	// (100 - 10%) + 20% = 108
	require.Equal(t, int64(108), total.Amount())
}
