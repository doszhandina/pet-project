package service

import (
	"fmt"
	"order-5/internal/entities"
)

func (s *Service) OrderCreate(order entities.Order) (int, error) {
	order.Status = entities.StatusCreated

	id, err := s.repo.OrderCreate(order)
	if err != nil {
		return 0, fmt.Errorf("error creating order: %w", err)
	}
	return id, nil
}
