package handler

import "order-5/internal/entities"

type Service interface {
	OrderCreate(order entities.Order) (int, error)
}

type Handler struct {
	svc Service
}

func New(s Service) *Handler {
	return &Handler{svc: s}
}
