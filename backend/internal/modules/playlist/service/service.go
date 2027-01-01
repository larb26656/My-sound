package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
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
	Playlist *model.Playlist
	CoverURL *string
}

type Detail struct {
	Playlist *model.Playlist
	CoverURL *string
	TrackIDs []string
	Tracks   []libraryapi.PlaylistTrack
}

func New(repo repository.Repository, tracks libraryapi.PlaylistTracks, files fileapi.Files, tx database.Transactor) *Service {
	return &Service{repo: repo, tracks: tracks, files: files, tx: tx}
}

func (s *Service) Create(ctx context.Context, name string, description *string) (*model.Playlist, error) {
	now := time.Now().UTC()
	p := &model.Playlist{ID: uuid.NewString(), CreatedAt: now, TrackIDs: []string{}}
	if err := editPlaylist(p, name, description, now); err != nil {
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

func (s *Service) List(ctx context.Context) ([]*model.Playlist, error) {
	return s.repo.ListAll(ctx)
}

// ListPage returns Playlists newest first, using ID to break creation-time ties.
func (s *Service) ListPage(ctx context.Context, token string, pageSize int) ([]*model.Playlist, string, error) {
	return cursor.Paginate(token, pageSize,
		func(position *repository.PlaylistListCursor, limit int) ([]*model.Playlist, error) {
			return s.repo.List(ctx, position, limit)
		},
		func(playlist *model.Playlist) repository.PlaylistListCursor {
			return repository.PlaylistListCursor{CreatedAt: playlist.CreatedAt.UnixNano(), ID: playlist.ID}
		},
	)
}

// ListViews returns a page of Playlists with resolved cover URLs.
func (s *Service) ListViews(ctx context.Context, token string, pageSize int) ([]View, string, error) {
	playlists, next, err := s.ListPage(ctx, token, pageSize)
	if err != nil {
		return nil, "", err
	}
	views := make([]View, 0, len(playlists))
	for _, p := range playlists {
		view, err := s.view(ctx, p)
		if err != nil {
			return nil, "", err
		}
		views = append(views, view)
	}
	return views, next, nil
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
		result = &Detail{Playlist: p, CoverURL: coverURL, TrackIDs: append([]string{}, p.TrackIDs...), Tracks: tracks}
		return nil
	})
	return result, err
}

// GetPage returns a Playlist and one page of its Tracks in playlist order.
func (s *Service) GetPage(ctx context.Context, id, token string, pageSize int) (*Detail, string, error) {
	detail, err := s.Get(ctx, id)
	if err != nil {
		return nil, "", err
	}
	start, err := pageStart(detail.TrackIDs, token)
	if err != nil {
		return nil, "", err
	}
	if pageSize < 1 || pageSize > 100 {
		return nil, "", apperr.InvalidInput.New("Invalid page size")
	}
	end := start + pageSize
	if end > len(detail.Tracks) {
		end = len(detail.Tracks)
	}
	next := ""
	if end < len(detail.Tracks) {
		next, err = encodeAfter(detail.Tracks[end-1].ID)
		if err != nil {
			return nil, "", err
		}
	}
	detail.Tracks = detail.Tracks[start:end]
	return detail, next, nil
}

func (s *Service) mutate(ctx context.Context, id string, fn func(context.Context, *model.Playlist) error) (*model.Playlist, error) {
	var p *model.Playlist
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

func (s *Service) Edit(ctx context.Context, id string, name *string, description *string, setDescription bool) (*model.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *model.Playlist) error {
		updatedName := p.Name
		if name != nil {
			updatedName = *name
		}
		updatedDescription := p.Description
		if setDescription {
			updatedDescription = description
		}
		return editPlaylist(p, updatedName, updatedDescription, time.Now())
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

func (s *Service) Add(ctx context.Context, id, trackID string) (*model.Playlist, error) {
	return s.mutate(ctx, id, func(ctx context.Context, p *model.Playlist) error {
		tracks, err := s.tracks.PlaylistTracks(ctx, []string{trackID})
		if err != nil {
			return err
		}
		if len(tracks) != 1 || tracks[0].ID != trackID {
			return fmt.Errorf("resolve playlist track %q: unexpected provider result", trackID)
		}
		if tracks[0].State != "ready" {
			return apperr.ResourceConflict.New("Track is not ready")
		}
		return addTrack(p, trackID, time.Now())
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

func (s *Service) Remove(ctx context.Context, id, trackID string) (*model.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *model.Playlist) error { return removeTrack(p, trackID, time.Now()) })
}

// RemoveView removes a Track and resolves the Playlist cover URL.
func (s *Service) RemoveView(ctx context.Context, id, trackID string) (View, error) {
	p, err := s.Remove(ctx, id, trackID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) Reorder(ctx context.Context, id string, ids []string) (*model.Playlist, error) {
	return s.mutate(ctx, id, func(_ context.Context, p *model.Playlist) error { return reorderTracks(p, ids, time.Now()) })
}

// ReorderView reorders Tracks and resolves the Playlist cover URL.
func (s *Service) ReorderView(ctx context.Context, id string, ids []string) (View, error) {
	p, err := s.Reorder(ctx, id, ids)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) view(ctx context.Context, p *model.Playlist) (View, error) {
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

func editPlaylist(p *model.Playlist, name string, description *string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 200 {
		return apperr.InvalidInput.New("Name must contain 1 to 200 characters")
	}
	var descriptionCopy *string
	if description != nil {
		value := *description
		descriptionCopy = &value
	}
	p.Name, p.Description, p.UpdatedAt = name, descriptionCopy, now.UTC()
	return nil
}

func addTrack(p *model.Playlist, id string, now time.Time) error {
	for _, existing := range p.TrackIDs {
		if existing == id {
			return apperr.ResourceConflict.New("Track is already in playlist")
		}
	}
	p.TrackIDs = append(p.TrackIDs, id)
	p.UpdatedAt = now.UTC()
	return nil
}

func removeTrack(p *model.Playlist, id string, now time.Time) error {
	for i, existing := range p.TrackIDs {
		if existing == id {
			p.TrackIDs = append(p.TrackIDs[:i], p.TrackIDs[i+1:]...)
			p.UpdatedAt = now.UTC()
			return nil
		}
	}
	return apperr.ResourceNotFound.New("Track is not in playlist")
}

func reorderTracks(p *model.Playlist, ids []string, now time.Time) error {
	if len(ids) != len(p.TrackIDs) {
		return apperr.ResourceConflict.New("Track order does not match playlist")
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range p.TrackIDs {
		seen[id] = true
	}
	for _, id := range ids {
		if !seen[id] {
			return apperr.ResourceConflict.New("Track order does not match playlist")
		}
		delete(seen, id)
	}
	p.TrackIDs = append([]string{}, ids...)
	p.UpdatedAt = now.UTC()
	return nil
}
