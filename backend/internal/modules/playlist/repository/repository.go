package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/playlist/domain"
)

type Repository interface {
	Create(context.Context, *domain.Playlist) error
	Get(context.Context, string) (*domain.Playlist, error)
	List(context.Context) ([]*domain.Playlist, error)
	Save(context.Context, *domain.Playlist) error
	Delete(context.Context, string) error
}
