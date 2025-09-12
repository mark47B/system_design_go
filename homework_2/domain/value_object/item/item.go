package valueobject

import (
	valueobject "bis_system_architecture/ddd/store/domain/value_object/money"
	"errors"

	"github.com/google/uuid"
)

type ProductID uuid.UUID // value object

// value object
type Item struct {
	productID ProductID
	count     int
	price     valueobject.Money
}

func NewItem(productID ProductID, count int, price valueobject.Money) (Item, error) {
	if count <= 0 {
		return Item{}, errors.New("quantity must be positive")
	}
	return Item{
		productID: productID,
		count:     count,
		price:     price,
	}, nil
}

func (i *Item) Total() valueobject.Money {
	return i.price.Multiply(int(i.count))
}
func (i *Item) ProductID() ProductID     { return i.productID }
func (i *Item) Count() int               { return i.count }
func (i *Item) Price() valueobject.Money { return i.price }

func (i *Item) Add(count int) { i.count = i.count + count }
