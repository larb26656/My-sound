package domain

import "time"

type Bucket string

const (
	Public  Bucket = "public"
	Private Bucket = "private"
)

type State string

const (
	Pending  State = "pending"
	Ready    State = "ready"
	Rejected State = "rejected"
)

// File holds lifecycle facts needed to enforce upload and read rules.
type File struct {
	ID                   string
	Bucket               Bucket
	State                State
	ConfirmationDeadline time.Time
	VerifiedMediaType    string
	ActualSize           int64
	RejectionReason      string
}

func (f File) CanUpload(at time.Time) bool {
	return f.State == Pending && at.Before(f.ConfirmationDeadline)
}

func (f File) CanRenew(at time.Time) bool { return f.CanUpload(at) }

func (f File) CanRead(bucket Bucket) bool {
	return f.State == Ready && f.Bucket == bucket
}

func (f File) Confirm(mediaType string, size int64, at time.Time) (File, error) {
	if !f.CanUpload(at) || mediaType == "" || size < 0 {
		return File{}, ErrUploadIneligible
	}
	f.State = Ready
	f.VerifiedMediaType = mediaType
	f.ActualSize = size
	return f, nil
}

func (f File) Reject(reason string) (File, error) {
	if f.State != Pending || reason == "" {
		return File{}, ErrUploadIneligible
	}
	f.State = Rejected
	f.RejectionReason = reason
	return f, nil
}
