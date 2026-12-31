package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

const coverBucket = "public"

func (s *Service) StartCoverUpload(ctx context.Context, id, name string) (fileapi.Upload, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return fileapi.Upload{}, err
	}
	return s.files.StartUpload(ctx, fileapi.StartUploadInput{Bucket: coverBucket, ObjectKey: "tracks/" + id + "/cover/" + uuid.NewString(), OriginalName: name, AllowedMediaTypes: []string{"image/webp"}, ValidatorID: "cover-webp", ByteLimit: 5 << 20})
}

func (s *Service) ConfirmCoverUpload(ctx context.Context, id, fileID string) (*domain.Track, error) {
	return confirmed(s.confirmCoverUpload(ctx, id, fileID))
}

// confirmCoverUpload returns a rejection reason separately so that an enclosing
// transaction can commit the rejection.
func (s *Service) confirmCoverUpload(ctx context.Context, id, fileID string) (*domain.Track, string, error) {
	var track *domain.Track
	var rejection string
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		track, err = s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		loc, err := s.files.GetLocation(ctx, fileID)
		if err != nil {
			return err
		}
		prefix := "tracks/" + id + "/cover/"
		if loc.Bucket != coverBucket || !strings.HasPrefix(loc.ObjectKey, prefix) || strings.Contains(strings.TrimPrefix(loc.ObjectKey, prefix), "/") {
			return apperr.InvalidInput.New("File does not belong to track")
		}
		result, err := s.files.Confirm(ctx, fileID)
		if err != nil {
			return err
		}
		if result.RejectionReason != "" {
			rejection = result.RejectionReason
			return nil
		}
		old := track.CoverFileID
		if old != nil && *old == fileID {
			return nil
		}
		track.CoverFileID, track.CoverKey, track.UpdatedAt = cloneString(&fileID), nil, s.now().UTC()
		if err := s.repo.UpdateCover(ctx, track); err != nil {
			return err
		}
		if old != nil {
			return s.files.MarkDeleted(ctx, *old)
		}
		return nil
	})
	if err != nil {
		return nil, "", fmt.Errorf("confirm track cover: %w", err)
	}
	return track, rejection, nil
}

func (s *Service) RemoveCover(ctx context.Context, id string) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		track, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		old := track.CoverFileID
		track.CoverFileID, track.CoverKey, track.UpdatedAt = nil, nil, s.now().UTC()
		if err := s.repo.UpdateCover(ctx, track); err != nil {
			return err
		}
		if old != nil {
			return s.files.MarkDeleted(ctx, *old)
		}
		return nil
	})
}
