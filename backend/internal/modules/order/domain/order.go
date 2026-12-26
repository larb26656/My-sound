package domain

import (
	"time"

	"github.com/google/uuid"
)

// Item is one Order line holding a Product snapshot taken when it was written.
type Item struct {
	ID                uuid.UUID
	ProductID         uuid.UUID
	ProductName       string
	ProductPriceCents int64
	Quantity          int
}

// TotalCents returns the line total for this Item.
func (i Item) TotalCents() int64 { return i.ProductPriceCents * int64(i.Quantity) }

// Order is a customer order made of Item lines referencing Products.
type Order struct {
	ID        uuid.UUID
	Items     []Item
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewOrder creates an Order with the given Items at now.
func NewOrder(items []Item, now time.Time) *Order {
	return &Order{
		ID:        uuid.New(),
		Items:     cloneItems(items),
		CreatedAt: now.UTC(),
		UpdatedAt: now.UTC(),
	}
}

// ReplaceItems swaps the Items for new ones and stamps UpdatedAt at now.
func (o *Order) ReplaceItems(items []Item, now time.Time) {
	o.Items = cloneItems(items)
	o.UpdatedAt = now.UTC()
}

// TotalCents returns the sum of every Item total.
func (o *Order) TotalCents() int64 {
	var total int64
	for _, item := range o.Items {
		total += item.TotalCents()
	}
	return total
}

func cloneItems(items []Item) []Item {
	cloned := make([]Item, len(items))
	copy(cloned, items)
	for i := range cloned {
		cloned[i].ID = uuid.New()
	}
	return cloned
}
