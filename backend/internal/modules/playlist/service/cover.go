package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

func (s *Service) StartCoverUpload(ctx context.Context, id, name string) (fileapi.Upload, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return fileapi.Upload{}, err
	}
	return s.files.StartUpload(ctx, fileapi.StartUploadInput{Bucket: "public", ObjectKey: "playlists/" + id + "/cover/" + uuid.NewString(), OriginalName: name, AllowedMediaTypes: []string{"image/webp"}, ValidatorID: "cover-webp", ByteLimit: 5 << 20})
}

func (s *Service) ConfirmCoverUpload(ctx context.Context, id, fileID string) (*domain.Playlist, error) {
	var p *domain.Playlist
	var rejection string
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		p, err = s.repo.Get(ctx, id)
		if err != nil {
			return err
		}
		loc, err := s.files.GetLocation(ctx, fileID)
		if err != nil {
			return err
		}
		prefix := "playlists/" + id + "/cover/"
		if loc.Bucket != "public" || !strings.HasPrefix(loc.ObjectKey, prefix) || strings.Contains(strings.TrimPrefix(loc.ObjectKey, prefix), "/") {
			return apperr.InvalidInput.New("File does not belong to playlist")
		}
		result, err := s.files.Confirm(ctx, fileID)
		if err != nil {
			return err
		}
		if result.RejectionReason != "" {
			rejection = result.RejectionReason
			return nil
		}
		old := p.CoverFileID
		if old != nil && *old == fileID {
			return nil
		}
		p.CoverFileID, p.UpdatedAt = &fileID, time.Now().UTC()
		if err := s.repo.Save(ctx, p); err != nil {
			return err
		}
		if old != nil {
			return s.files.MarkDeleted(ctx, *old)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("confirm playlist cover: %w", err)
	}
	if rejection != "" {
		return nil, apperr.InvalidInput.New(rejection)
	}
	return p, nil
}

// ConfirmCoverUploadView attaches a cover and resolves the Playlist cover URL.
func (s *Service) ConfirmCoverUploadView(ctx context.Context, id, fileID string) (View, error) {
	p, err := s.ConfirmCoverUpload(ctx, id, fileID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, p)
}

func (s *Service) RemoveCover(ctx context.Context, id string) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		p, err := s.repo.Get(ctx, id)
		if err != nil {
			return err
		}
		old := p.CoverFileID
		p.CoverFileID, p.UpdatedAt = nil, time.Now().UTC()
		if err := s.repo.Save(ctx, p); err != nil {
			return err
		}
		if old != nil {
			return s.files.MarkDeleted(ctx, *old)
		}
		return nil
	})
}
