
### Запуск
```
go run ./cmd
```

### Структура 
```
.
├── app
│ ├── notifier.go # Определение интерфейса Notifier (контракт уведомлений)
│ └── usecase
│ ├── order_service.go # Доменный сервис для работы с заказами (скидки, налоги, оплата)
│ └── order_service_test.go # Тесты для доменного сервиса
├── cmd
│ └── main.go # Точка входа (пример запуска)
├── domain
│ ├── order
│ │ ├── order.go # Агрегат Order (управление заказом, статус, стоимость)
│ │ └── order_test.go # Тесты агрегата Order
│ └── value_object
│ ├── item
│ │ ├── item.go # Value Object: OrderItem
│ │ └── item_test.go
│ └── money
│ ├── money.go # Value Object: Money
│ └── money_test.go
├── infrastructure
│ └── notification
│ ├── mail.go # Инфраструктурный сервис EmailNotifier
│ └── mail_test.go # Тесты инфраструктурного сервиса
├── go.mod
├── go.sum
```