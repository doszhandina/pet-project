package repo

import (
	"order-5/internal/entities"
	"sync"
)

// Repo - моковая БД в памяти, данные живут до перезапуска сервиса
type Repo struct {
	mu     sync.Mutex
	orders map[int]entities.Order
	nextId int
}

func New() *Repo {
	return &Repo{
		orders: make(map[int]entities.Order),
		nextId: 1,
	}
}
