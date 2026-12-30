package sqlite

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

func (r *Repository) UpdateMembershipPositions(ctx context.Context, memberships []domain.Membership) error {
	for _, m := range memberships {
		result, err := r.db.ExecContext(ctx, `UPDATE collection_tracks SET position = ? WHERE collection_id = ? AND track_id = ?`,
			m.Position(), m.CollectionID(), m.TrackID())
		count, err := database.AffectedRows(result, err, "update collection membership position")
		if err != nil {
			return err
		}
		if count == 0 {
			return apperr.ResourceConflict.New("Track order does not match collection")
		}
	}
	return nil
}
