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

// Verified is opaque evidence returned by the File provider.
type Verified struct {
	id, mediaType string
	size          int64
	proof         *byte
}

func NewVerified(id, mediaType string, size int64, proof *byte) Verified {
	return Verified{id: id, mediaType: mediaType, size: size, proof: proof}
}

func (v Verified) Values(proof *byte) (id, mediaType string, size int64, valid bool) {
	if proof == nil || v.proof != proof {
		return "", "", 0, false
	}
	return v.id, v.mediaType, v.size, true
}

type Provider interface {
	Start(context.Context, StartRequest) (Upload, error)
	Renew(context.Context, string, time.Duration) (Upload, error)
	Verify(context.Context, string) (Verified, error)
	Confirm(context.Context, Verified) error
	PublicURL(context.Context, string) (string, error)
	PresignGET(context.Context, string, time.Duration) (Download, error)
}
