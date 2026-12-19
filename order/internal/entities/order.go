package entities

const StatusCreated = "created"

type Order struct {
	ID     int
	Status string
	Amount int
}
