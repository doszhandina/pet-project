package service

import "order-5/internal/entities"

type Repo interface {
	OrderCreate(order entities.Order) (int, error)
}

type Service struct {
	repo Repo
}

func New(repo Repo) *Service {
	return &Service{
		repo: repo,
	}
}
