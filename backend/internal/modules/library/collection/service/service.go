package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/repository"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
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

func (s *Service) view(ctx context.Context, collection *model.Collection) (View, error) {
	coverURL, err := s.files.CoverURL(ctx, collection.CoverFileID)
	if err != nil {
		return View{}, fmt.Errorf("resolve collection cover URL: %w", err)
	}
	return View{Collection: collection, CoverURL: coverURL}, nil
}

func (s *Service) Create(ctx context.Context, input CreateCollectionInput) (*model.Collection, error) {
	now := s.now()
	collection := &model.Collection{ID: uuid.NewString(), CreatedAt: now.UTC()}
	err := editCollection(collection, input.Name, input.Description, input.Type, now)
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
func (s *Service) Edit(ctx context.Context, input EditCollectionInput) (*model.Collection, error) {
	var edited *model.Collection
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		name, description, kind := collection.Name, collection.Description, collection.Type
		if input.Name != nil {
			name = *input.Name
		}
		if input.SetDescription {
			description = input.Description
		}
		if input.Type != nil {
			kind = *input.Type
		}
		if err := editCollection(collection, name, description, kind, s.now()); err != nil {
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
		return s.deleteCoverFile(ctx, collection.CoverFileID)
	})
	if err != nil {
		return fmt.Errorf("delete collection: %w", err)
	}
	return nil
}

// List returns every Collection newest first.
func (s *Service) List(ctx context.Context) ([]*model.Collection, error) {
	collections, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	return collections, nil
}

// ListPage returns Collections newest first, using ID to break creation-time ties.
func (s *Service) ListPage(ctx context.Context, token string, pageSize int) ([]*model.Collection, string, error) {
	return cursor.Paginate(token, pageSize,
		func(position *repository.CollectionListCursor, limit int) ([]*model.Collection, error) {
			return s.repo.List(ctx, position, limit)
		},
		func(collection *model.Collection) repository.CollectionListCursor {
			return repository.CollectionListCursor{CreatedAt: collection.CreatedAt.UnixNano(), ID: collection.ID}
		},
	)
}

// ListViews returns a page of Collections newest first with resolved cover URLs.
func (s *Service) ListViews(ctx context.Context, token string, pageSize int) ([]View, string, error) {
	collections, next, err := s.ListPage(ctx, token, pageSize)
	if err != nil {
		return nil, "", err
	}
	views := make([]View, 0, len(collections))
	for _, collection := range collections {
		view, err := s.view(ctx, collection)
		if err != nil {
			return nil, "", err
		}
		views = append(views, view)
	}
	return views, next, nil
}
