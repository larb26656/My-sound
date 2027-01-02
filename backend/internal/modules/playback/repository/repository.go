package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/playback/model"
)

type Repository interface {
	Get(ctx context.Context, trackID string) (*model.Progress, error)
	Latest(ctx context.Context) (*model.Progress, error)
	Upsert(ctx context.Context, progress *model.Progress) error
	KeepLatest(ctx context.Context, limit int) error
	Delete(ctx context.Context, trackID string) error
}
