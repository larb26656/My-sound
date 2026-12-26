package domain

import (
	"time"

	"github.com/google/uuid"
)

// Product is one item the shop sells, priced in minor currency units.
type Product struct {
	ID          uuid.UUID
	Name        string
	Description string
	PriceCents  int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewProduct creates a Product at now.
func NewProduct(name, description string, priceCents int64, now time.Time) *Product {
	return &Product{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		PriceCents:  priceCents,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
}

// Update replaces the name, description, and price and stamps UpdatedAt at now.
func (p *Product) Update(name, description string, priceCents int64, now time.Time) {
	p.Name = name
	p.Description = description
	p.PriceCents = priceCents
	p.UpdatedAt = now.UTC()
}
