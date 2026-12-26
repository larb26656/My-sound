package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/product/domain"
)

// Repository persists Products.
type Repository interface {
	Create(ctx context.Context, product *domain.Product) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context) ([]domain.Product, error)
	Update(ctx context.Context, product *domain.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
}
