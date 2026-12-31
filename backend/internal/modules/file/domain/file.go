package domain

import "time"

type State string

const (
	Pending  State = "pending"
	Ready    State = "ready"
	Rejected State = "rejected"
	Deleted  State = "deleted"
)

// File is the persisted state of an upload.
type File struct {
	ID                   string
	OriginalName         string
	ValidatorID          string
	ByteLimit            int64
	CreatedAt            time.Time
	ConfirmationDeadline time.Time
	Bucket               string
	ObjectKey            string
	AllowedMediaTypes    []string
	State                State
	VerifiedMediaType    string
	ActualSize           int64
	RejectionReason      string
}
