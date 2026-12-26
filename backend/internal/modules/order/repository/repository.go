package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/order/domain"
)

// Repository persists Orders and their Items.
type Repository interface {
	Create(ctx context.Context, order *domain.Order) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	List(ctx context.Context) ([]domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error
	Delete(ctx context.Context, id uuid.UUID) error
}
