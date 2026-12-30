package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

// Repository persists tracks.
type Repository interface {
	List(ctx context.Context, position *TrackListCursor, limit int) ([]*domain.Track, error)
	// ListByIDs returns the Tracks that exist among ids, in no particular order.
	ListByIDs(ctx context.Context, ids []string) ([]*domain.Track, error)
	Create(ctx context.Context, track *domain.Track) error
	GetByID(ctx context.Context, id string) (*domain.Track, error)
	UpdateMetadata(ctx context.Context, track *domain.Track) error
	UpdateState(ctx context.Context, track *domain.Track) error
	UpdateCover(ctx context.Context, track *domain.Track) error
	Delete(ctx context.Context, id string) error
}
