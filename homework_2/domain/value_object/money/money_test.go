package valueobject_test

import (
	"testing"

	vo "bis_system_architecture/ddd/store/domain/value_object/money"

	"github.com/stretchr/testify/require"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name      string
		amount    int64
		currency  string
		expectErr bool
	}{
		{"valid money", 100, "USD", false},
		{"zero money", 0, "USD", false},
		{"negative money", -10, "USD", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := vo.NewMoney(tt.amount, tt.currency)
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.amount, m.Amount())
				require.Equal(t, tt.currency, m.Currency())
			}
		})
	}
}

func TestMoneyAdd(t *testing.T) {
	m1, _ := vo.NewMoney(100, "USD")
	m2, _ := vo.NewMoney(50, "USD")

	sum, err := m1.Add(m2)
	require.NoError(t, err)
	require.Equal(t, int64(150), sum.Amount())
	require.Equal(t, "USD", sum.Currency())
}

func TestMoneySubstract(t *testing.T) {
	m, _ := vo.NewMoney(100, "USD")
	res := m.Substract(30)
	require.Equal(t, int64(70), res.Amount())
	require.Equal(t, "USD", res.Currency())
}

func TestMoneyMultiply(t *testing.T) {
	m, _ := vo.NewMoney(100, "USD")
	res := m.Multiply(3)
	require.Equal(t, int64(300), res.Amount())
	require.Equal(t, "USD", res.Currency())
}

func TestMoneyMultiplyPercent(t *testing.T) {
	m, _ := vo.NewMoney(200, "USD")
	res := m.MultiplyPercent(0.25)
	require.Equal(t, int64(50), res.Amount())
	require.Equal(t, "USD", res.Currency())
}
