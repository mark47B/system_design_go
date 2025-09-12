package valueobject

import "errors"

type Money struct { // value object
	amount   int64
	currency string
}

func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, errors.New("amount must be non-negative")
	}
	return Money{amount: amount, currency: currency}, nil
}

func (m *Money) Add(v Money) (Money, error) {
	return Money{amount: m.amount + v.amount, currency: m.currency}, nil
}

func (m *Money) Substract(v int64) Money {
	return Money{amount: m.amount - v, currency: m.currency}
}

func (m Money) Multiply(qty int) Money {
	return Money{amount: m.amount * int64(qty), currency: m.currency}
}

func (m Money) MultiplyPercent(p float64) Money {
	return Money{amount: int64(float64(m.amount) * p), currency: m.currency}
}

func (m Money) Amount() int64 {
	return m.amount
}

func (m Money) Currency() string {
	return m.currency
}
