package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

// Repository persists radio stations.
type Repository interface {
	Create(ctx context.Context, station *domain.RadioStation) error
	GetByID(ctx context.Context, id string) (*domain.RadioStation, error)
	List(ctx context.Context, position *RadioStationListCursor, limit int) ([]*domain.RadioStation, error)
	Update(ctx context.Context, station *domain.RadioStation) error
	Delete(ctx context.Context, id string) error
}
