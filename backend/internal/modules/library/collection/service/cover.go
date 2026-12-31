package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

const (
	coverBucket    = "public"
	coverByteLimit = 5 << 20
)

func coverKeyPrefix(collectionID string) string { return "collections/" + collectionID + "/cover/" }

// StartCoverUpload reserves a File for a Collection's next cover.
func (s *Service) StartCoverUpload(ctx context.Context, id, name string) (fileapi.Upload, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return fileapi.Upload{}, fmt.Errorf("load collection for cover upload: %w", err)
	}
	upload, err := s.files.StartUpload(ctx, fileapi.StartUploadInput{
		Bucket:            coverBucket,
		ObjectKey:         coverKeyPrefix(id) + uuid.NewString(),
		OriginalName:      name,
		AllowedMediaTypes: []string{"image/webp"},
		ValidatorID:       "cover-webp",
		ByteLimit:         coverByteLimit,
	})
	if err != nil {
		return fileapi.Upload{}, fmt.Errorf("start collection cover upload: %w", err)
	}
	return upload, nil
}

// ConfirmCoverUpload attaches an uploaded File as the Collection's cover and
// deletes the cover it replaces.
func (s *Service) ConfirmCoverUpload(ctx context.Context, id, fileID string) (*model.Collection, error) {
	var collection *model.Collection
	var rejection string
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		if collection, err = s.repo.GetByID(ctx, id); err != nil {
			return err
		}
		location, err := s.files.GetLocation(ctx, fileID)
		if err != nil {
			return err
		}
		key, owned := strings.CutPrefix(location.ObjectKey, coverKeyPrefix(id))
		if location.Bucket != coverBucket || !owned || strings.Contains(key, "/") {
			return apperr.InvalidInput.New("File does not belong to collection")
		}
		result, err := s.files.Confirm(ctx, fileID)
		if err != nil {
			return err
		}
		if result.RejectionReason != "" {
			// Commit the rejection before reporting it.
			rejection = result.RejectionReason
			return nil
		}
		if current := collection.CoverFileID; current != nil && *current == fileID {
			return nil
		}
		return s.replaceCover(ctx, collection, &fileID)
	})
	if err != nil {
		return nil, fmt.Errorf("confirm collection cover: %w", err)
	}
	if rejection != "" {
		return nil, apperr.InvalidInput.New(rejection)
	}
	return collection, nil
}

// ConfirmCoverUploadView attaches a cover and resolves the Collection cover URL.
func (s *Service) ConfirmCoverUploadView(ctx context.Context, id, fileID string) (View, error) {
	collection, err := s.ConfirmCoverUpload(ctx, id, fileID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, collection)
}

// RemoveCover detaches and deletes a Collection's cover.
func (s *Service) RemoveCover(ctx context.Context, id string) error {
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		return s.replaceCover(ctx, collection, nil)
	})
	if err != nil {
		return fmt.Errorf("remove collection cover: %w", err)
	}
	return nil
}

func (s *Service) replaceCover(ctx context.Context, collection *model.Collection, fileID *string) error {
	previous := collection.CoverFileID
	collection.CoverFileID = cloneString(fileID)
	collection.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateCover(ctx, collection); err != nil {
		return err
	}
	return s.deleteCoverFile(ctx, previous)
}

func (s *Service) deleteCoverFile(ctx context.Context, fileID *string) error {
	if fileID == nil {
		return nil
	}
	return s.files.MarkDeleted(ctx, *fileID)
}
