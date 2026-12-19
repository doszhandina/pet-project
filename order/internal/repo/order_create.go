package repo

import "order-5/internal/entities"

// OrderCreate сохраняет заказ и возвращает его id
func (r *Repo) OrderCreate(order entities.Order) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order.ID = r.nextId
	r.nextId++
	r.orders[order.ID] = order

	return order.ID, nil
}
