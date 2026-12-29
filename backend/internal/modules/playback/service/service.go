package service

import (
	"context"
	"fmt"
	"time"

	"github.com/larb26656/plot/backend/internal/modules/playback/domain"
	"github.com/larb26656/plot/backend/internal/modules/playback/repository"
	trackapi "github.com/larb26656/plot/backend/internal/modules/track/api"
	"github.com/larb26656/plot/backend/internal/platform/apperr"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

type Service struct {
	repo   repository.Repository
	tracks trackapi.Tracks
	tx     database.Transactor
}

func New(repo repository.Repository, tracks trackapi.Tracks, tx database.Transactor) *Service {
	return &Service{repo: repo, tracks: tracks, tx: tx}
}

func (s *Service) GetProgress(ctx context.Context, trackID string) (*domain.Progress, error) {
	p, err := s.repo.Get(ctx, trackID)
	if err != nil {
		return nil, fmt.Errorf("get playback progress: %w", err)
	}
	return p, nil
}

func (s *Service) SaveProgress(ctx context.Context, trackID string, positionSeconds int) (*domain.Progress, error) {
	if positionSeconds < 0 {
		return nil, apperr.InvalidInput.New("Position must be nonnegative")
	}
	var p *domain.Progress
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		duration, err := s.tracks.DurationSeconds(ctx, trackID)
		if err != nil {
			return fmt.Errorf("load track: %w", err)
		}
		if positionSeconds > duration {
			return apperr.InvalidInput.New("Position exceeds track duration")
		}
		p = &domain.Progress{TrackID: trackID, PositionSeconds: positionSeconds, UpdatedAt: time.Now().UTC()}
		if err := s.repo.Upsert(ctx, p); err != nil {
			return fmt.Errorf("save playback progress: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}
