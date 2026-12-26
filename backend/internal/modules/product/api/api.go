package api

import (
	"context"

	"github.com/google/uuid"
)

// ProductView is the Product data other modules may read.
type ProductView struct {
	ID         uuid.UUID
	Name       string
	PriceCents int64
}

// Reader reads Products for other modules. It exposes reads only; storage
// stays inside the product module and bootstrap wires implementations.
type Reader interface {
	Get(ctx context.Context, id uuid.UUID) (ProductView, error)
}
