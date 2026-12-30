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

func (s *Service) Edit(ctx context.Context, id string, input EditRadioStationInput) (*domain.RadioStation, error) {
	station, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load radio station for edit: %w", err)
	}
	if err := station.Edit(input.Name, input.StreamURL); err != nil {
		return nil, fmt.Errorf("edit radio station: %w", err)
	}
	if err := s.repo.Update(ctx, station); err != nil {
		return nil, fmt.Errorf("save radio station: %w", err)
	}
	return station, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete radio station: %w", err)
	}
	return nil
}
