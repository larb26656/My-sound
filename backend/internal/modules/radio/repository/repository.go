package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
)

// Repository persists radio stations.
type Repository interface {
	Create(ctx context.Context, station *domain.RadioStation) error
	List(ctx context.Context) ([]*domain.RadioStation, error)
}
