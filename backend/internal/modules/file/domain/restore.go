package domain

import (
	"fmt"

	"github.com/google/uuid"
)

// StoredFile contains the persisted state needed to restore a File.
type StoredFile struct {
	ID string
	NewFileInput
	State             State
	VerifiedMediaType string
	ActualSize        int64
	RejectionReason   string
}

// RestoreFile validates persisted fields and reconstructs a File without
// creating a new identity or bypassing its state transition rules.
func RestoreFile(stored StoredFile) (*File, error) {
	if _, err := uuid.Parse(stored.ID); err != nil {
		return nil, fmt.Errorf("invalid file ID: %w", err)
	}
	file, err := NewFile(stored.NewFileInput)
	if err != nil {
		return nil, fmt.Errorf("restore file: %w", err)
	}
	file.id = stored.ID
	switch stored.State {
	case Pending:
		if stored.VerifiedMediaType != "" || stored.ActualSize != 0 || stored.RejectionReason != "" {
			return nil, fmt.Errorf("invalid pending file metadata")
		}
	case Ready, Deleted:
		if stored.RejectionReason != "" {
			return nil, fmt.Errorf("invalid ready file metadata")
		}
		if err := file.MarkReady(stored.VerifiedMediaType, stored.ActualSize); err != nil {
			return nil, fmt.Errorf("restore ready file: %w", err)
		}
		if stored.State == Deleted {
			if err := file.MarkDeleted(); err != nil {
				return nil, fmt.Errorf("restore deleted file: %w", err)
			}
		}
	case Rejected:
		if stored.VerifiedMediaType != "" || stored.ActualSize != 0 {
			return nil, fmt.Errorf("invalid rejected file metadata")
		}
		if err := file.Reject(stored.RejectionReason); err != nil {
			return nil, fmt.Errorf("restore rejected file: %w", err)
		}
	default:
		return nil, fmt.Errorf("invalid file state %q", stored.State)
	}
	return file, nil
}
