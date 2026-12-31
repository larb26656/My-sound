package sqlite

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/file/model"
)

// validateStoredFile rejects corrupted rows before they reach the service or storage adapter.
func validateStoredFile(f *model.File) error {
	if _, err := uuid.Parse(f.ID); err != nil {
		return fmt.Errorf("invalid file ID: %w", err)
	}
	if strings.TrimSpace(f.Bucket) == "" || f.ObjectKey == "" || strings.Contains(f.ObjectKey, `\`) || strings.TrimSpace(f.OriginalName) == "" || f.ByteLimit <= 0 || f.CreatedAt.IsZero() || !f.ConfirmationDeadline.After(f.CreatedAt) || len(f.AllowedMediaTypes) == 0 {
		return fmt.Errorf("invalid file upload details")
	}
	for _, part := range strings.Split(f.ObjectKey, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("invalid file upload details")
		}
	}
	for _, media := range f.AllowedMediaTypes {
		if strings.TrimSpace(media) == "" {
			return fmt.Errorf("invalid allowed media type")
		}
	}
	switch f.State {
	case model.Pending:
		if f.VerifiedMediaType != "" || f.ActualSize != 0 || f.RejectionReason != "" {
			return fmt.Errorf("invalid pending file metadata")
		}
	case model.Ready, model.Deleted:
		allowed := false
		for _, media := range f.AllowedMediaTypes {
			if media == f.VerifiedMediaType {
				allowed = true
				break
			}
		}
		if f.RejectionReason != "" || strings.TrimSpace(f.VerifiedMediaType) == "" || !allowed || f.ActualSize < 0 || f.ActualSize > f.ByteLimit {
			return fmt.Errorf("invalid ready file metadata")
		}
	case model.Rejected:
		if f.VerifiedMediaType != "" || f.ActualSize != 0 || strings.TrimSpace(f.RejectionReason) == "" {
			return fmt.Errorf("invalid rejected file metadata")
		}
	default:
		return fmt.Errorf("invalid file state %q", f.State)
	}
	return nil
}
