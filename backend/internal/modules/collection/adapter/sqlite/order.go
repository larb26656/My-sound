package sqlite

import (
	"context"
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

func (r *Repository) UpdateMembershipPositions(ctx context.Context, memberships []domain.Membership) error {
	for _, m := range memberships {
		result, err := r.db.ExecContext(ctx, `UPDATE collection_tracks SET position = ? WHERE collection_id = ? AND track_id = ?`,
			m.Position(), m.CollectionID(), m.TrackID())
		if err != nil {
			return fmt.Errorf("update collection membership position: %w", err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("update collection membership position rows: %w", err)
		}
		if count == 0 {
			return apperr.ResourceConflict.New("Track order does not match collection")
		}
	}
	return nil
}
