// Package api defines the File module contract for other modules.
package api

import (
	"context"
	"io"
	"time"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_files.go -package=mocks . Files

// Files grants access to the File lifecycle. Callers authorize access and own
// the association between a File and their own entities.
type Files interface {
	StartUpload(context.Context, StartUploadInput) (Upload, error)
	RenewUpload(context.Context, RenewUploadInput) (Upload, error)
	Confirm(context.Context, string) (Confirmation, error)
	MarkDeleted(context.Context, string) error
	GetLocation(context.Context, string) (Location, error)
	Open(context.Context, string) (io.ReadCloser, error)
	GetReadURL(context.Context, GetReadURLInput) (ReadURL, error)
	// CoverURL returns the application-controlled unsigned read URL of a cover
	// File. A nil file ID returns nil. The media handler still checks File state
	// on every read.
	CoverURL(context.Context, *string) (*string, error)
}

type StartUploadInput struct {
	Bucket            string
	ObjectKey         string
	OriginalName      string
	AllowedMediaTypes []string
	ValidatorID       string
	ByteLimit         int64
	PutLifetime       time.Duration
}
type (
	RenewUploadInput struct {
		FileID      string
		PutLifetime time.Duration
	}
	GetReadURLInput struct {
		FileID      string
		GetLifetime time.Duration
	}
	Upload struct {
		FileID    string
		PutURL    string
		ExpiresAt time.Time
	}
	File struct {
		ID           string
		OriginalName string
		MediaType    string
		Size         int64
	}
	// Confirmation reports either a ready File or a rejection. Rejection is a
	// successful result so that callers using an ambient transaction can commit
	// the rejection before reporting it to their own caller. Do not attach a
	// rejected File. A non-nil error must abort the transaction.
	Confirmation struct {
		File            File
		RejectionReason string
	}
	ReadURL struct {
		URL       string
		ExpiresAt *time.Time
	}
)

// Location identifies the feature-owned reservation for a File.
type Location struct{ Bucket, ObjectKey string }
