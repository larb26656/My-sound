package service

import "github.com/google/uuid"

// ItemInput is one requested Order line.
type ItemInput struct {
	ProductID uuid.UUID
	Quantity  int
}

// OrderInput is the writable payload for creating or updating an Order.
type OrderInput struct {
	Items []ItemInput
}
