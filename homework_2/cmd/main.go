package main

import (
	app "bis_system_architecture/ddd/store/app/usecase"
	entity "bis_system_architecture/ddd/store/domain/order"
	valueobject "bis_system_architecture/ddd/store/domain/value_object/item"
	valueobject_money "bis_system_architecture/ddd/store/domain/value_object/money"

	notification "bis_system_architecture/ddd/store/infrastructure/notification"
	"fmt"

	"github.com/google/uuid"
)

func main() {
	notifier := notification.NewEmailNotifier("127.0.0.1:25")

	// Создаём заказ
	order, _ := entity.NewOrder("RUB", 0, 0)

	// Создаём сервис заказа
	orderService, err := app.NewOrderService(notifier, order)
	if err != nil {
		panic(fmt.Errorf("cannot create order service: %w", err))
	}

	// Создаём товар (должен быть отдельный репозиторий)
	productID := valueobject.ProductID(uuid.New())
	price, _ := valueobject_money.NewMoney(1000, "RUB") // 1000 RUB за штуку
	item, err := valueobject.NewItem(productID, 2, price)
	if err != nil {
		panic(fmt.Errorf("cannot create item: %w", err))
	}

	// Добавляем товар в заказ
	if err := order.AddItem(item); err != nil {
		panic(fmt.Errorf("cannot add item: %w", err))
	}

	// Применяем скидку
	if err := orderService.ApplyDiscount(0.1); err != nil { // 10%
		panic(fmt.Errorf("cannot apply discount: %w", err))
	}

	// Применяем налог
	if err := orderService.ApplyTaxRate(0.2); err != nil { // 20%
		panic(fmt.Errorf("cannot apply tax: %w", err))
	}

	// Оплачиваем заказ
	if err := orderService.PayOrder(); err != nil {
		panic(fmt.Errorf("cannot pay order: %w", err))
	}

	// Считаем итог
	total, err := orderService.Total()
	if err != nil {
		panic(fmt.Errorf("cannot compute total: %w", err))
	}

	fmt.Printf("Итоговая сумма заказа: %d %s\n", total.Amount(), total.Currency())
}
