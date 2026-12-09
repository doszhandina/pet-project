# Pet project 5: микросервисы на Go

Учебная система из трёх сервисов: клиент создаёт заказ и оплачивает его, а сервис нотификаций сообщает о каждом событии.

## Сервисы

| Сервис | Что делает | Принимает | Отправляет |
|---|---|---|---|
| **order** | Создаёт заказы и хранит их статус | REST `:8080` | gRPC → payment, события → Kafka |
| **payment** | Проводит оплату заказа | gRPC `:50051` | события → Kafka |
| **notification** | Печатает события в консоль | Kafka | stdout |

## Схема

```mermaid
flowchart LR
    client([Клиент])
    order[order]
    payment[payment]
    kafka[(Kafka)]
    notification[notification]

    client -->|REST| order
    order -->|gRPC: Pay| payment
    order -->|order.created| kafka
    payment -->|payment.succeeded / payment.failed| kafka
    kafka --> notification
```

## Как это работает

1. Клиент создаёт заказ через `POST /orders`. **order** сохраняет его со статусом `NEW` и отправляет в Kafka событие `order.created`.
2. Клиент оплачивает заказ через `POST /orders/{id}/pay`. **order** вызывает `Pay` у **payment** по gRPC.
3. **payment** проводит оплату, отправляет в Kafka `payment.succeeded` или `payment.failed` и возвращает результат. Для простоты оплата отклоняется, если `amount > 100000`.
4. **order** меняет статус заказа на `PAID` или `FAILED`.
5. **notification** читает оба топика и печатает каждое событие:

   ```
   [orders]   order.created     order_id=1 amount=1500
   [payments] payment.succeeded order_id=1
   ```

## REST API (order)

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/orders` | Создать заказ |
| `GET` | `/orders/{id}` | Получить заказ |
| `POST` | `/orders/{id}/pay` | Оплатить заказ |

```json
// POST /orders
{ "user_id": 1, "amount": 1500 }
```

## gRPC (payment)

```proto
service PaymentService {
  rpc Pay(PayRequest) returns (PayResponse);
}

message PayRequest  { int64 order_id = 1; int64 amount = 2; }
message PayResponse { bool success = 1; string payment_id = 2; }
```

## Kafka

| Топик | Пишет | События |
|---|---|---|
| `orders` | order | `order.created` |
| `payments` | payment | `payment.succeeded`, `payment.failed` |

**notification** подписан на оба топика. Формат события:

```json
{ "type": "order.created", "order_id": 1, "amount": 1500 }
```
author DI. dddd