package service

import (
	"context"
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
type Detail struct {
	Playlist *domain.Playlist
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
func (s *Service) List(ctx context.Context) ([]*domain.Playlist, error) { return s.repo.List(ctx) }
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
		result = &Detail{Playlist: p, Tracks: tracks}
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

func (s *Service) Remove(ctx context.Context, id, trackID string) (*domain.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *domain.Playlist) error { return p.Remove(trackID, time.Now()) })
}

func (s *Service) Reorder(ctx context.Context, id string, ids []string) (*domain.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *domain.Playlist) error { return p.Reorder(ids, time.Now()) })
}
func (s *Service) WithFiles(files fileapi.Files) *Service { s.files = files; return s }

// CoverURL returns the application-controlled read URL of a playlist cover.
func (s *Service) CoverURL(ctx context.Context, fileID *string) (*string, error) {
	if fileID == nil {
		return nil, nil
	}
	if s.files == nil {
		return fileapi.CoverURL(fileID), nil
	}
	return s.files.CoverURL(ctx, fileID)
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
