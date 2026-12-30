package repository

import (
	"context"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
)

// Repository persists File metadata. All methods participate in the ambient
// transaction carried by ctx when one exists.
type Repository interface {
	// Create reserves the bucket and object key for a pending File.
	Create(ctx context.Context, file *domain.File) error
	GetByID(ctx context.Context, id string) (*domain.File, error)
	GetByLocation(ctx context.Context, bucket, objectKey string) (*domain.File, error)
	// ListByBuckets returns Files stored in any of the given buckets, ordered by ID.
	ListByBuckets(ctx context.Context, buckets []string) ([]*domain.File, error)
	// UpdateState changes a pending File to ready or rejected, or a ready File
	// to deleted. A stale transition fails instead of overwriting another one.
	UpdateState(ctx context.Context, file *domain.File) error
	// UpdateLocation persists a migrated bucket and object key for an existing File.
	UpdateLocation(ctx context.Context, file *domain.File) error
	// ListCleanupCandidates returns rejected Files and pending Files whose
	// confirmation deadline is at or before pendingBefore, ordered by ID.
	// Pass the last ID as afterID to continue a scan, or an empty string to start.
	ListCleanupCandidates(ctx context.Context, pendingBefore time.Time, afterID string, limit int) ([]*domain.File, error)
	// DeleteExpired deletes an expired pending or rejected record. pendingBefore
	// must account for the maximum upload URL lifetime; rejectedBefore is the
	// rejection retention cutoff. Ready Files are never deleted.
	DeleteExpired(ctx context.Context, id string, pendingBefore, rejectedBefore time.Time) error
}
