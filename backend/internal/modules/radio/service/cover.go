package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

func (s *Service) CoverURL(ctx context.Context, id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}
	return s.files.CoverURL(ctx, id)
}

func (s *Service) StartCoverUpload(ctx context.Context, id, name string) (fileapi.Upload, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return fileapi.Upload{}, err
	}
	return s.files.StartUpload(ctx, fileapi.StartUploadInput{Bucket: "public", ObjectKey: "radio-stations/" + id + "/cover/" + uuid.NewString(), OriginalName: name, AllowedMediaTypes: []string{"image/webp"}, ValidatorID: "cover-webp", ByteLimit: 5 << 20})
}

func (s *Service) ConfirmCoverUpload(ctx context.Context, id, fileID string) error {
	var rejection string
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		station, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		loc, err := s.files.GetLocation(ctx, fileID)
		if err != nil {
			return err
		}
		prefix := "radio-stations/" + id + "/cover/"
		if loc.Bucket != "public" || !strings.HasPrefix(loc.ObjectKey, prefix) || strings.Contains(strings.TrimPrefix(loc.ObjectKey, prefix), "/") {
			return apperr.InvalidInput.New("File does not belong to radio station")
		}
		result, err := s.files.Confirm(ctx, fileID)
		if err != nil {
			return err
		}
		if result.RejectionReason != "" {
			rejection = result.RejectionReason
			return nil
		}
		old := station.CoverFileID()
		if old != nil && *old == fileID {
			return nil
		}
		station.SetCoverFileID(&fileID)
		if err = s.repo.Update(ctx, station); err != nil {
			return err
		}
		if old != nil {
			return s.files.MarkDeleted(ctx, *old)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if rejection != "" {
		return apperr.InvalidInput.New(rejection)
	}
	return nil
}

func (s *Service) RemoveCover(ctx context.Context, id string) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		station, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		old := station.CoverFileID()
		station.SetCoverFileID(nil)
		if err = s.repo.Update(ctx, station); err != nil {
			return err
		}
		if old != nil {
			return s.files.MarkDeleted(ctx, *old)
		}
		return nil
	})
}
