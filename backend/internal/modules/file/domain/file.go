package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

type State string

const (
	Pending  State = "pending"
	Ready    State = "ready"
	Rejected State = "rejected"
	Deleted  State = "deleted"
)

// MarkDeleted makes a ready file unavailable for further reads.
func (f *File) MarkDeleted() error {
	if f.state == Deleted {
		return nil
	}
	if f.state != Ready {
		return apperr.ResourceConflict.New("Only a ready file can be deleted")
	}
	f.state = Deleted
	return nil
}

// NewFileInput describes the upload rule and reserved storage location.
type NewFileInput struct {
	Bucket               string
	ObjectKey            string
	OriginalName         string
	AllowedMediaTypes    []string
	ValidatorID          string
	ByteLimit            int64
	CreatedAt            time.Time
	ConfirmationDeadline time.Time
}

// File represents an upload tracked through verification.
type File struct {
	id                   string
	originalName         string
	validatorID          string
	byteLimit            int64
	createdAt            time.Time
	confirmationDeadline time.Time
	bucket               string
	objectKey            string
	allowedMediaTypes    []string
	state                State
	verifiedMediaType    string
	actualSize           int64
	rejectionReason      string
}

func NewFile(input NewFileInput) (*File, error) {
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
	return &File{
		id: uuid.NewString(), originalName: input.OriginalName, validatorID: input.ValidatorID,
		byteLimit: input.ByteLimit, createdAt: input.CreatedAt.UTC(), confirmationDeadline: input.ConfirmationDeadline.UTC(),
		bucket: input.Bucket, objectKey: input.ObjectKey, allowedMediaTypes: append([]string(nil), input.AllowedMediaTypes...), state: Pending,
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

func (f *File) ID() string                      { return f.id }
func (f *File) OriginalName() string            { return f.originalName }
func (f *File) ValidatorID() string             { return f.validatorID }
func (f *File) ByteLimit() int64                { return f.byteLimit }
func (f *File) CreatedAt() time.Time            { return f.createdAt }
func (f *File) ConfirmationDeadline() time.Time { return f.confirmationDeadline }

func (f *File) Bucket() string    { return f.bucket }
func (f *File) ObjectKey() string { return f.objectKey }

// AssignVerifiedObjectKey records the extension-bearing key after content
// verification, while the File is still pending confirmation.
func (f *File) AssignVerifiedObjectKey(objectKey string) error {
	if f.state != Pending {
		return ErrFileNotPending.New("Only a pending file can receive a verified object key")
	}
	if !validObjectKey(objectKey) {
		return apperr.InvalidInput.New("Invalid file upload details")
	}
	f.objectKey = objectKey
	return nil
}

// Relocate moves a stored File to another bucket and object key. Migration uses
// this after the bytes have been copied to the destination.
func (f *File) Relocate(bucket, objectKey string) error {
	switch f.state {
	case Pending, Ready, Rejected, Deleted:
	default:
		return apperr.ResourceConflict.New("File cannot be relocated")
	}
	if strings.TrimSpace(bucket) == "" || !validObjectKey(objectKey) {
		return apperr.InvalidInput.New("Invalid file upload details")
	}
	f.bucket = bucket
	f.objectKey = objectKey
	return nil
}
func (f *File) AllowedMediaTypes() []string { return append([]string(nil), f.allowedMediaTypes...) }
func (f *File) State() State                { return f.state }
func (f *File) VerifiedMediaType() string   { return f.verifiedMediaType }
func (f *File) ActualSize() int64           { return f.actualSize }
func (f *File) RejectionReason() string     { return f.rejectionReason }

// MarkReady records the verified content of a pending upload.
func (f *File) MarkReady(mediaType string, size int64) error {
	if f.state != Pending {
		return ErrFileNotPending.New("Only a pending file can be verified")
	}
	if strings.TrimSpace(mediaType) == "" || size < 0 || size > f.byteLimit {
		return apperr.InvalidInput.New("Invalid verified file details")
	}
	allowed := false
	for _, candidate := range f.allowedMediaTypes {
		if candidate == mediaType {
			allowed = true
			break
		}
	}
	if !allowed {
		return apperr.InvalidInput.New("Verified media type is not allowed")
	}
	f.verifiedMediaType, f.actualSize, f.state = mediaType, size, Ready
	return nil
}

// Reject records why a pending upload failed verification.
func (f *File) Reject(reason string) error {
	if f.state != Pending {
		return ErrFileNotPending.New("Only a pending file can be rejected")
	}
	if strings.TrimSpace(reason) == "" {
		return apperr.InvalidInput.New("Rejection reason is required")
	}
	f.rejectionReason, f.state = reason, Rejected
	return nil
}
