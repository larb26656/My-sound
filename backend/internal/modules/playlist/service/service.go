package service

import (
	"context"
	"fmt"
	"time"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

type Service struct {
	repo   repository.Repository
	tracks libraryapi.PlaylistTracks
	tx     database.Transactor
	files  fileapi.Files
}

// View is a Playlist with its resolved cover URL.
type View struct {
	Playlist *domain.Playlist
	CoverURL *string
}

type Detail struct {
	Playlist *domain.Playlist
	CoverURL *string
	Tracks   []libraryapi.PlaylistTrack
}

func New(repo repository.Repository, tracks libraryapi.PlaylistTracks, tx database.Transactor) *Service {
	return &Service{repo: repo, tracks: tracks, tx: tx}
}

func (s *Service) Create(ctx context.Context, name string, description *string) (*domain.Playlist, error) {
	p, err := domain.New(name, description, time.Now())
	if err != nil {
		return nil, err
	}
	return p, s.repo.Create(ctx, p)
}

// CreateView creates a Playlist and resolves its cover URL.
func (s *Service) CreateView(ctx context.Context, name string, description *string) (View, error) {
	p, err := s.Create(ctx, name, description)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) List(ctx context.Context) ([]*domain.Playlist, error) { return s.repo.List(ctx) }

// ListViews returns Playlists with resolved cover URLs.
func (s *Service) ListViews(ctx context.Context) ([]View, error) {
	playlists, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(playlists))
	for _, p := range playlists {
		view, err := s.view(ctx, p)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Detail, error) {
	var result *Detail
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		p, err := s.repo.Get(ctx, id)
		if err != nil {
			return err
		}
		tracks, err := s.tracks.PlaylistTracks(ctx, p.TrackIDs)
		if err != nil {
			return err
		}
		coverURL, err := s.coverURL(ctx, p.CoverFileID)
		if err != nil {
			return err
		}
		result = &Detail{Playlist: p, CoverURL: coverURL, Tracks: tracks}
		return nil
	})
	return result, err
}

func (s *Service) mutate(ctx context.Context, id string, fn func(context.Context, *domain.Playlist) error) (*domain.Playlist, error) {
	var p *domain.Playlist
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		p, err = s.repo.Get(ctx, id)
		if err != nil {
			return err
		}
		if err = fn(ctx, p); err != nil {
			return err
		}
		return s.repo.Save(ctx, p)
	})
	return p, err
}

func (s *Service) Edit(ctx context.Context, id string, name *string, description *string, setDescription bool) (*domain.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *domain.Playlist) error {
		updatedName := p.Name
		if name != nil {
			updatedName = *name
		}
		updatedDescription := p.Description
		if setDescription {
			updatedDescription = description
		}
		return p.Edit(updatedName, updatedDescription, time.Now())
	})
}

// EditView edits a Playlist and resolves its cover URL.
func (s *Service) EditView(ctx context.Context, id string, name *string, description *string, setDescription bool) (View, error) {
	p, err := s.Edit(ctx, id, name, description, setDescription)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) Add(ctx context.Context, id, trackID string) (*domain.Playlist, error) {
	return s.mutate(ctx, id, func(ctx context.Context, p *domain.Playlist) error {
		tracks, err := s.tracks.PlaylistTracks(ctx, []string{trackID})
		if err != nil {
			return err
		}
		if tracks[0].State != "ready" {
			return apperr.ResourceConflict.New("Track is not ready")
		}
		return p.Add(trackID, time.Now())
	})
}

// AddView adds a Track and resolves the Playlist cover URL.
func (s *Service) AddView(ctx context.Context, id, trackID string) (View, error) {
	p, err := s.Add(ctx, id, trackID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) Remove(ctx context.Context, id, trackID string) (*domain.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *domain.Playlist) error { return p.Remove(trackID, time.Now()) })
}

// RemoveView removes a Track and resolves the Playlist cover URL.
func (s *Service) RemoveView(ctx context.Context, id, trackID string) (View, error) {
	p, err := s.Remove(ctx, id, trackID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) Reorder(ctx context.Context, id string, ids []string) (*domain.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *domain.Playlist) error { return p.Reorder(ids, time.Now()) })
}

// ReorderView reorders Tracks and resolves the Playlist cover URL.
func (s *Service) ReorderView(ctx context.Context, id string, ids []string) (View, error) {
	p, err := s.Reorder(ctx, id, ids)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) WithFiles(files fileapi.Files) *Service { s.files = files; return s }

func (s *Service) view(ctx context.Context, p *domain.Playlist) (View, error) {
	coverURL, err := s.coverURL(ctx, p.CoverFileID)
	if err != nil {
		return View{}, err
	}
	return View{Playlist: p, CoverURL: coverURL}, nil
}

func (s *Service) coverURL(ctx context.Context, fileID *string) (*string, error) {
	if fileID == nil {
		return nil, nil
	}
	coverURL, err := s.files.CoverURL(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("resolve playlist cover URL: %w", err)
	}
	return coverURL, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if s.files == nil {
		return s.repo.Delete(ctx, id)
	}
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		p, err := s.repo.Get(ctx, id)
		if err != nil {
			return err
		}
		if err := s.repo.Delete(ctx, id); err != nil {
			return err
		}
		if p.CoverFileID != nil {
			return s.files.MarkDeleted(ctx, *p.CoverFileID)
		}
		return nil
	})
}
