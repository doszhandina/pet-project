package dto

import "errors"

type OrderCreateDTO struct {
	Amount int `json:"amount"`
}

func (o OrderCreateDTO) Validate() error {
	if o.Amount < 1 || o.Amount > 100_000 {
		return errors.New("invalid amount field")
	}
	return nil
}

type OrderCreateResponse struct {
	ID int `json:"id"`
}
