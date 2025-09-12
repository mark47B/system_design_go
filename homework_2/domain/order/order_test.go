package entity_test

import (
	"testing"

	entity "bis_system_architecture/ddd/store/domain/order"
	valueobject_item "bis_system_architecture/ddd/store/domain/value_object/item"
	valueobject_money "bis_system_architecture/ddd/store/domain/value_object/money"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func mustMoney(amount int64, currency string) valueobject_money.Money {
	m, err := valueobject_money.NewMoney(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

func mustItem(productID uuid.UUID, count int, price valueobject_money.Money) valueobject_item.Item {
	it, err := valueobject_item.NewItem(valueobject_item.ProductID(productID), count, price)
	if err != nil {
		panic(err)
	}
	return it
}

func TestNewOrder(t *testing.T) {
	tests := []struct {
		name      string
		currency  string
		discount  float64
		taxRate   float64
		expectErr bool
	}{
		{"valid order", "USD", 0.1, 0.2, false},
		{"invalid discount", "USD", -0.5, 0.1, true},
		{"invalid tax", "USD", 0.1, 2.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o, err := entity.NewOrder(tt.currency, tt.discount, tt.taxRate)
			if tt.expectErr {
				require.Error(t, err)
				require.Nil(t, o)
			} else {
				require.NoError(t, err)
				require.NotNil(t, o)
			}
		})
	}
}

func TestAddItem(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)
	productID := uuid.New()
	item := mustItem(productID, 1, mustMoney(100, "USD"))

	err := order.AddItem(item)
	require.NoError(t, err)
	require.Len(t, order.Items(), 1)

	err = order.AddItem(mustItem(productID, 2, mustMoney(100, "USD")))
	require.NoError(t, err)
	require.Equal(t, 3, order.Items()[0].Count())

	err = order.AddItem(mustItem(uuid.New(), 1, mustMoney(50, "EUR")))
	require.Error(t, err)
}

func TestDelItem(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)
	productID := uuid.New()
	order.AddItem(mustItem(productID, 1, mustMoney(100, "USD")))

	err := order.DelItem(uuid.New()) // чужой id
	require.Error(t, err)

	err = order.DelItem(uuid.UUID(productID)) // правильный id
	require.NoError(t, err)
	require.Len(t, order.Items(), 0)
}

func TestPay(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)

	// нельзя оплатить пустой заказ
	err := order.Pay()
	require.Error(t, err)

	// добавляем item
	order.AddItem(mustItem(uuid.New(), 1, mustMoney(100, "USD")))
	err = order.Pay()
	require.NoError(t, err)

	// повторная оплата — ошибка
	err = order.Pay()
	require.Error(t, err)
}

func TestSetDiscountAndTax(t *testing.T) {
	order, _ := entity.NewOrder("USD", 0, 0)

	err := order.SetyDiscount(0.2)
	require.NoError(t, err)

	err = order.SetyDiscount(-1)
	require.Error(t, err)

	err = order.SetTaxRate(0.15)
	require.NoError(t, err)

	err = order.SetTaxRate(2.0)
	require.Error(t, err)
}

func TestTotal(t *testing.T) {
	tests := []struct {
		name      string
		items     []valueobject_item.Item
		discount  float64
		taxRate   float64
		expectAmt int64
	}{
		{
			name:      "empty order",
			items:     []valueobject_item.Item{},
			discount:  0,
			taxRate:   0,
			expectAmt: 0,
		},
		{
			name: "no discount, no tax",
			items: []valueobject_item.Item{
				mustItem(uuid.New(), 1, mustMoney(100, "USD")),
				mustItem(uuid.New(), 2, mustMoney(50, "USD")),
			},
			discount:  0,
			taxRate:   0,
			expectAmt: 200, // 100 + (2*50)
		},
		{
			name: "with discount",
			items: []valueobject_item.Item{
				mustItem(uuid.New(), 1, mustMoney(100, "USD")),
			},
			discount:  0.1,
			taxRate:   0,
			expectAmt: 90, // 100 - 10%
		},
		{
			name: "with tax",
			items: []valueobject_item.Item{
				mustItem(uuid.New(), 1, mustMoney(100, "USD")),
			},
			discount:  0,
			taxRate:   0.2,
			expectAmt: 120, // 100 + 20%
		},
		{
			name: "with discount and tax",
			items: []valueobject_item.Item{
				mustItem(uuid.New(), 1, mustMoney(200, "USD")),
			},
			discount:  0.25,
			taxRate:   0.1,
			expectAmt: 165, // (200 - 25%) = 150 + 10% = 165
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, _ := entity.NewOrder("USD", tt.discount, tt.taxRate)
			for _, i := range tt.items {
				_ = order.AddItem(i)
			}

			total, err := order.Total()
			require.NoError(t, err)
			require.Equal(t, tt.expectAmt, total.Amount())
		})
	}
}
