package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
)

type Repository interface {
	Create(ctx context.Context, collection *domain.Collection) error
	GetByID(ctx context.Context, id string) (*domain.Collection, error)
	// List returns every Collection, newest first.
	List(ctx context.Context) ([]*domain.Collection, error)
}
