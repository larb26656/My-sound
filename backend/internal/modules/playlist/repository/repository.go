package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

type Repository interface {
	Create(context.Context, *model.Playlist) error
	Get(context.Context, string) (*model.Playlist, error)
	ListAll(context.Context) ([]*model.Playlist, error)
	List(context.Context, *PlaylistListCursor, int) ([]*model.Playlist, error)
	Save(context.Context, *model.Playlist) error
	Delete(context.Context, string) error
}
