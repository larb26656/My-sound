package service

import (
	"context"
	"fmt"
	"time"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/repository"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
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

func (s *Service) view(ctx context.Context, collection *domain.Collection) (View, error) {
	coverURL, err := s.files.CoverURL(ctx, collection.CoverFileID())
	if err != nil {
		return View{}, fmt.Errorf("resolve collection cover URL: %w", err)
	}
	return View{Collection: collection, CoverURL: coverURL}, nil
}

func (s *Service) Create(ctx context.Context, input CreateCollectionInput) (*domain.Collection, error) {
	collection, err := domain.NewCollection(domain.Details{Name: input.Name, Description: input.Description, Type: input.Type}, s.now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, collection); err != nil {
		return nil, fmt.Errorf("create collection: %w", err)
	}
	return collection, nil
}

// CreateView creates a Collection and resolves its cover URL.
func (s *Service) CreateView(ctx context.Context, input CreateCollectionInput) (View, error) {
	collection, err := s.Create(ctx, input)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, collection)
}

// Edit changes a Collection's details and leaves its Memberships untouched.
func (s *Service) Edit(ctx context.Context, input EditCollectionInput) (*domain.Collection, error) {
	var edited *domain.Collection
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		details := collection.Details()
		if input.Name != nil {
			details.Name = *input.Name
		}
		if input.SetDescription {
			details.Description = input.Description
		}
		if input.Type != nil {
			details.Type = *input.Type
		}
		if err := collection.Edit(details, s.now()); err != nil {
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

// EditView edits a Collection and resolves its cover URL.
func (s *Service) EditView(ctx context.Context, input EditCollectionInput) (View, error) {
	collection, err := s.Edit(ctx, input)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, collection)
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

// ListViews returns Collections newest first with resolved cover URLs.
func (s *Service) ListViews(ctx context.Context) ([]View, error) {
	collections, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(collections))
	for _, collection := range collections {
		view, err := s.view(ctx, collection)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}
