package valueobject_test

import (
	"testing"

	vo "bis_system_architecture/ddd/store/domain/value_object/item"
	valueobject_money "bis_system_architecture/ddd/store/domain/value_object/money"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// хелпер для создания Money
func mustMoney(amount int64, currency string) valueobject_money.Money {
	m, err := valueobject_money.NewMoney(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

func TestNewItem(t *testing.T) {
	productID := vo.ProductID(uuid.New())

	tests := []struct {
		name      string
		count     int
		expectErr bool
	}{
		{"valid count", 1, false},
		{"zero count", 0, true},
		{"negative count", -5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := vo.NewItem(productID, tt.count, mustMoney(100, "USD"))
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.count, item.Count())
				require.Equal(t, mustMoney(100, "USD"), item.Price())
				require.Equal(t, productID, item.ProductID())
			}
		})
	}
}

func TestItemTotal(t *testing.T) {
	productID := vo.ProductID(uuid.New())
	item, _ := vo.NewItem(productID, 3, mustMoney(50, "USD"))

	total := item.Total()
	require.Equal(t, int64(150), total.Amount())
	require.Equal(t, "USD", total.Currency())
}

func TestItemAdd(t *testing.T) {
	productID := vo.ProductID(uuid.New())
	item, _ := vo.NewItem(productID, 2, mustMoney(30, "USD"))

	item.Add(3)
	require.Equal(t, 5, item.Count())

	item.Add(0)
	require.Equal(t, 5, item.Count())
}
