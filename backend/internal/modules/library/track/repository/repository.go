package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

// Repository persists tracks.
type Repository interface {
	GetNote(ctx context.Context, id string) (string, error)
	SaveNote(ctx context.Context, id, content string) error
	GetTranscript(ctx context.Context, id string) (*model.Transcript, error)
	SaveTranscript(ctx context.Context, transcript *model.Transcript) error
	List(ctx context.Context, position *TrackListCursor, limit int) ([]*model.Track, error)
	// ListByIDs returns the Tracks that exist among ids, in no particular order.
	ListByIDs(ctx context.Context, ids []string) ([]*model.Track, error)
	Create(ctx context.Context, track *model.Track) error
	GetByID(ctx context.Context, id string) (*model.Track, error)
	UpdateMetadata(ctx context.Context, track *model.Track) error
	UpdateState(ctx context.Context, track *model.Track) error
	UpdateCover(ctx context.Context, track *model.Track) error
	Delete(ctx context.Context, id string) error
}
