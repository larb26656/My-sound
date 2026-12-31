package service

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/file/model"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

type newFileInput struct {
	Bucket               string
	ObjectKey            string
	OriginalName         string
	AllowedMediaTypes    []string
	ValidatorID          string
	ByteLimit            int64
	CreatedAt            time.Time
	ConfirmationDeadline time.Time
}

// MarkDeleted makes a ready file unavailable for further reads.
func markDeleted(f *model.File) error {
	if f.State == model.Deleted {
		return nil
	}
	if f.State != model.Ready {
		return apperr.ResourceConflict.New("Only a ready file can be deleted")
	}
	f.State = model.Deleted
	return nil
}

func newFile(input newFileInput) (*model.File, error) {
	if strings.TrimSpace(input.Bucket) == "" || !validObjectKey(input.ObjectKey) ||
		strings.TrimSpace(input.OriginalName) == "" || input.ByteLimit <= 0 ||
		input.CreatedAt.IsZero() || !input.ConfirmationDeadline.After(input.CreatedAt) || len(input.AllowedMediaTypes) == 0 {
		return nil, apperr.InvalidInput.New("Invalid file upload details")
	}
	for _, mediaType := range input.AllowedMediaTypes {
		if strings.TrimSpace(mediaType) == "" {
			return nil, apperr.InvalidInput.New("Allowed media types must not be empty")
		}
	}
	return &model.File{
		ID: uuid.NewString(), OriginalName: input.OriginalName, ValidatorID: input.ValidatorID,
		ByteLimit: input.ByteLimit, CreatedAt: input.CreatedAt.UTC(), ConfirmationDeadline: input.ConfirmationDeadline.UTC(),
		Bucket: input.Bucket, ObjectKey: input.ObjectKey, AllowedMediaTypes: append([]string(nil), input.AllowedMediaTypes...), State: model.Pending,
	}, nil
}

func validObjectKey(key string) bool {
	if key == "" || strings.Contains(key, `\`) {
		return false
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// AssignVerifiedObjectKey records the extension-bearing key after content
// verification, while the File is still pending confirmation.
func assignVerifiedObjectKey(f *model.File, objectKey string) error {
	if f.State != model.Pending {
		return repository.ErrFileNotPending.New("Only a pending file can receive a verified object key")
	}
	if !validObjectKey(objectKey) {
		return apperr.InvalidInput.New("Invalid file upload details")
	}
	f.ObjectKey = objectKey
	return nil
}

// Relocate moves a stored File to another bucket and object key. Migration uses
// this after the bytes have been copied to the destination.
func relocate(f *model.File, bucket, objectKey string) error {
	switch f.State {
	case model.Pending, model.Ready, model.Rejected, model.Deleted:
	default:
		return apperr.ResourceConflict.New("File cannot be relocated")
	}
	if strings.TrimSpace(bucket) == "" || !validObjectKey(objectKey) {
		return apperr.InvalidInput.New("Invalid file upload details")
	}
	f.Bucket = bucket
	f.ObjectKey = objectKey
	return nil
}

// MarkReady records the verified content of a pending upload.
func markReady(f *model.File, mediaType string, size int64) error {
	if f.State != model.Pending {
		return repository.ErrFileNotPending.New("Only a pending file can be verified")
	}
	if strings.TrimSpace(mediaType) == "" || size < 0 || size > f.ByteLimit {
		return apperr.InvalidInput.New("Invalid verified file details")
	}
	allowed := false
	for _, candidate := range f.AllowedMediaTypes {
		if candidate == mediaType {
			allowed = true
			break
		}
	}
	if !allowed {
		return apperr.InvalidInput.New("Verified media type is not allowed")
	}
	f.VerifiedMediaType, f.ActualSize, f.State = mediaType, size, model.Ready
	return nil
}

// Reject records why a pending upload failed verification.
func reject(f *model.File, reason string) error {
	if f.State != model.Pending {
		return repository.ErrFileNotPending.New("Only a pending file can be rejected")
	}
	if strings.TrimSpace(reason) == "" {
		return apperr.InvalidInput.New("Rejection reason is required")
	}
	f.RejectionReason, f.State = reason, model.Rejected
	return nil
}
