package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/playback/domain"
)

type Repository interface {
	Get(ctx context.Context, trackID string) (*domain.Progress, error)
	Upsert(ctx context.Context, progress *domain.Progress) error
}
