package service

import (
	"context"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/repository"
)

// Service coordinates radio station operations.
type Service struct {
	repo repository.Repository
	now  func() time.Time
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Create(ctx context.Context, input CreateRadioStationInput) (*domain.RadioStation, error) {
	station, err := domain.NewRadioStation(input.Name, input.StreamURL, s.now())
	if err != nil {
		return nil, fmt.Errorf("new radio station: %w", err)
	}
	if err := s.repo.Create(ctx, station); err != nil {
		return nil, fmt.Errorf("create radio station: %w", err)
	}
	return station, nil
}

// List returns radio stations newest first, using ID to break creation-time ties.
func (s *Service) List(ctx context.Context) ([]*domain.RadioStation, error) {
	stations, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list radio stations: %w", err)
	}
	return stations, nil
}
