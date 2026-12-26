// Package api defines the in-process File provider contract for feature modules.
package api

import (
	"context"
	"time"
)

type Bucket string

const (
	Public  Bucket = "public"
	Private Bucket = "private"
)

type StartRequest struct {
	Bucket            Bucket
	Key, OriginalName string
	AllowedMediaTypes []string
	ValidatorID       string
	ByteLimit         int64
	Lifetime          time.Duration
}
type Upload struct {
	ID, URL   string
	ExpiresAt time.Time
}
type Download struct {
	URL       string
	ExpiresAt time.Time
}

// Verified holds evidence returned by Verify. Callers must pass it unmodified to Confirm.
type Verified struct {
	ID, MediaType string
	Size          int64
}
type Provider interface {
	Start(context.Context, StartRequest) (Upload, error)
	Renew(context.Context, string, time.Duration) (Upload, error)
	Verify(context.Context, string) (Verified, error)
	Confirm(context.Context, Verified) error
	PublicURL(context.Context, string) (string, error)
	PresignGET(context.Context, string, time.Duration) (Download, error)
}
