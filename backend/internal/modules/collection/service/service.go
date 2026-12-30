package service

import (
	"context"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/collection/repository"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Service coordinates Collection operations.
type Service struct {
	repo   repository.Repository
	tracks trackapi.CollectionTracks
	files  fileapi.Files
	tx     database.Transactor
	now    func() time.Time
}

func New(repo repository.Repository, tracks trackapi.CollectionTracks, files fileapi.Files, tx database.Transactor) *Service {
	return &Service{repo: repo, tracks: tracks, files: files, tx: tx, now: time.Now}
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

// Edit changes a Collection's details and leaves its Memberships untouched.
func (s *Service) Edit(ctx context.Context, input EditCollectionInput) (*domain.Collection, error) {
	var edited *domain.Collection
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		name, description, kind := collection.Name(), collection.Description(), collection.Type()
		if input.Name != nil {
			name = *input.Name
		}
		if input.SetDescription {
			description = input.Description
		}
		if input.Type != nil {
			kind = *input.Type
		}
		if err := collection.Edit(name, description, kind, s.now()); err != nil {
			return err
		}
		edited = collection
		return s.repo.UpdateDetails(ctx, collection)
	})
	if err != nil {
		return nil, fmt.Errorf("edit collection: %w", err)
	}
	return edited, nil
}

// Delete removes a Collection and its cover and detaches its Tracks, which are kept.
func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.repo.Delete(ctx, id); err != nil {
			return err
		}
		return s.deleteCoverFile(ctx, collection.CoverFileID())
	})
	if err != nil {
		return fmt.Errorf("delete collection: %w", err)
	}
	return nil
}

// List returns Collections newest first.
func (s *Service) List(ctx context.Context) ([]*domain.Collection, error) {
	collections, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	return collections, nil
}
