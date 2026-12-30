package service

import (
	"context"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/collection/repository"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Service coordinates Collection operations.
type Service struct {
	repo   repository.Repository
	tracks trackapi.CollectionTracks
	tx     database.Transactor
	now    func() time.Time
}

func New(repo repository.Repository, tracks trackapi.CollectionTracks, tx database.Transactor) *Service {
	return &Service{repo: repo, tracks: tracks, tx: tx, now: time.Now}
}

func (s *Service) Create(ctx context.Context, input CreateCollectionInput) (*domain.Collection, error) {
	collection, err := domain.NewCollection(input.Name, input.Description, input.Type, s.now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, collection); err != nil {
		return nil, fmt.Errorf("create collection: %w", err)
	}
	return collection, nil
}

// List returns Collections newest first.
func (s *Service) List(ctx context.Context) ([]*domain.Collection, error) {
	collections, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	return collections, nil
}
