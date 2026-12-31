package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/model"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Service coordinates radio station operations.
type Service struct {
	repo  repository.Repository
	files fileapi.Files
	tx    database.Transactor
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) WithFiles(files fileapi.Files, tx database.Transactor) *Service {
	s.files = files
	s.tx = tx
	return s
}

func (s *Service) Create(ctx context.Context, input CreateRadioStationInput) (*model.RadioStation, error) {
	name, streamURL, err := normalizeDetails(input.Name, input.StreamURL)
	if err != nil {
		return nil, fmt.Errorf("new radio station: %w", err)
	}
	station := &model.RadioStation{ID: uuid.NewString(), Name: name, StreamURL: streamURL, CreatedAt: time.Now().UTC()}
	if err := s.repo.Create(ctx, station); err != nil {
		return nil, fmt.Errorf("create radio station: %w", err)
	}
	return station, nil
}

// List returns radio stations newest first, using ID to break creation-time ties.
func (s *Service) List(ctx context.Context, token string, pageSize int) ([]*model.RadioStation, string, error) {
	return cursor.Paginate(token, pageSize,
		func(position *repository.RadioStationListCursor, limit int) ([]*model.RadioStation, error) {
			return s.repo.List(ctx, position, limit)
		},
		func(station *model.RadioStation) repository.RadioStationListCursor {
			return repository.RadioStationListCursor{CreatedAt: station.CreatedAt.UnixNano(), ID: station.ID}
		},
	)
}

func (s *Service) Edit(ctx context.Context, id string, input EditRadioStationInput) (*model.RadioStation, error) {
	station, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load radio station for edit: %w", err)
	}
	name, streamURL, err := normalizeDetails(input.Name, input.StreamURL)
	if err != nil {
		return nil, fmt.Errorf("edit radio station: %w", err)
	}
	station.Name, station.StreamURL = name, streamURL
	if err := s.repo.Update(ctx, station); err != nil {
		return nil, fmt.Errorf("save radio station: %w", err)
	}
	return station, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if s.files == nil {
		return s.repo.Delete(ctx, id)
	}
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		station, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err = s.repo.Delete(ctx, id); err != nil {
			return err
		}
		if station.CoverFileID != nil {
			return s.files.MarkDeleted(ctx, *station.CoverFileID)
		}
		return nil
	})
}
