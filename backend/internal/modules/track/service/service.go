package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/larb26656/plot/backend/internal/modules/track/domain"
	"github.com/larb26656/plot/backend/internal/modules/track/repository"
	"github.com/larb26656/plot/backend/internal/platform/apperr"
	"github.com/larb26656/plot/backend/internal/platform/cursor"
)

// Service coordinates track operations.
type Service struct {
	repo repository.Repository
	now  func() time.Time
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Create(ctx context.Context, input CreateTrackInput) (*domain.Track, error) {
	if err := validateMetadata(input.Title, input.Artist); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.AudioKey) == "" {
		return nil, apperr.InvalidInput.New("Audio key is required")
	}
	if input.DurationSeconds < 0 {
		return nil, apperr.InvalidInput.New("Duration must not be negative")
	}
	track := domain.NewTrack(input.Title, input.Artist, input.CoverKey, input.AudioKey, input.DurationSeconds, s.now())
	if err := s.repo.Create(ctx, track); err != nil {
		return nil, fmt.Errorf("create track: %w", err)
	}
	return track, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Track, error) {
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	return track, nil
}

func (s *Service) EditMetadata(ctx context.Context, id string, input EditMetadataInput) (*domain.Track, error) {
	if err := validateMetadata(input.Title, input.Artist); err != nil {
		return nil, err
	}
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load track for metadata edit: %w", err)
	}
	track.EditMetadata(input.Title, input.Artist, s.now())
	if err := s.repo.UpdateMetadata(ctx, track); err != nil {
		return nil, fmt.Errorf("save track metadata: %w", err)
	}
	return track, nil
}

func (s *Service) MarkReady(ctx context.Context, id string) (*domain.Track, error) {
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load track to mark ready: %w", err)
	}
	track.UpdateToReady()
	if err := s.repo.UpdateState(ctx, track); err != nil {
		return nil, fmt.Errorf("save track state: %w", err)
	}
	return track, nil
}

func validateMetadata(title, artist string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(artist) == "" {
		return apperr.InvalidInput.New("Title and artist are required")
	}
	return nil
}

// List returns tracks newest first, using ID to break creation-time ties.
func (s *Service) List(ctx context.Context, token string, pageSize int) ([]*domain.Track, string, error) {
	return cursor.Paginate(token, pageSize,
		func(position *repository.TrackListCursor, limit int) ([]*domain.Track, error) {
			return s.repo.List(ctx, position, limit)
		},
		func(track *domain.Track) repository.TrackListCursor {
			return repository.TrackListCursor{CreatedAt: track.CreatedAt.UnixNano(), ID: track.ID}
		},
	)
}
