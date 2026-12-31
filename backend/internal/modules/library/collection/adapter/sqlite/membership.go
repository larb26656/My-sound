package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

const selectMembership = `SELECT track_id, collection_id, position, added_at FROM collection_tracks`

func scanMembership(row scanner) (model.Membership, error) {
	var stored model.Membership
	var addedAt int64
	if err := row.Scan(&stored.TrackID, &stored.CollectionID, &stored.Position, &addedAt); err != nil {
		return model.Membership{}, err
	}
	stored.AddedAt = time.Unix(0, addedAt).UTC()
	if strings.TrimSpace(stored.TrackID) == "" || strings.TrimSpace(stored.CollectionID) == "" {
		return model.Membership{}, fmt.Errorf("invalid membership identity")
	}
	if stored.Position < 0 {
		return model.Membership{}, fmt.Errorf("invalid membership position %d", stored.Position)
	}
	return stored, nil
}

func (r *Repository) ListMemberships(ctx context.Context, collectionID string) ([]model.Membership, error) {
	rows, err := r.db.QueryContext(ctx, selectMembership+` WHERE collection_id = ? ORDER BY position ASC, track_id ASC`, collectionID)
	if err != nil {
		return nil, fmt.Errorf("query collection memberships: %w", err)
	}
	defer func() { _ = rows.Close() }()
	memberships := []model.Membership{}
	for rows.Next() {
		membership, err := scanMembership(rows)
		if err != nil {
			return nil, fmt.Errorf("scan collection membership: %w", err)
		}
		memberships = append(memberships, membership)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read collection memberships: %w", err)
	}
	return memberships, nil
}

func (r *Repository) AddMembership(ctx context.Context, m model.Membership) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO collection_tracks (track_id, collection_id, position, added_at) VALUES (?, ?, ?, ?)`,
		m.TrackID, m.CollectionID, m.Position, m.AddedAt.UnixNano())
	if database.IsUniqueConstraintViolation(err, "collection_tracks.track_id") {
		return apperr.ResourceConflict.Wrap(err, "Track already belongs to a collection")
	}
	if err != nil {
		return fmt.Errorf("insert collection membership: %w", err)
	}
	return nil
}

func (r *Repository) CollectionsOfTracks(ctx context.Context, trackIDs []string) (map[string]*model.Collection, error) {
	result := map[string]*model.Collection{}
	if len(trackIDs) == 0 {
		return result, nil
	}
	encoded, err := json.Marshal(trackIDs)
	if err != nil {
		return nil, fmt.Errorf("encode track IDs: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT track_id, `+collectionColumns+`
		FROM collection_tracks JOIN collections ON collections.id = collection_tracks.collection_id
		WHERE track_id IN (SELECT value FROM json_each(?))`, string(encoded))
	if err != nil {
		return nil, fmt.Errorf("query collections of tracks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		row := &prefixedRow{row: rows}
		collection, err := scanCollection(row)
		if err != nil {
			return nil, fmt.Errorf("scan collection of track: %w", err)
		}
		result[row.prefix] = collection
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read collections of tracks: %w", err)
	}
	return result, nil
}

// prefixedRow scans a leading column before the columns scanCollection reads.
type prefixedRow struct {
	row    scanner
	prefix string
}

func (p *prefixedRow) Scan(dest ...any) error {
	return p.row.Scan(append([]any{&p.prefix}, dest...)...)
}

func (r *Repository) RemoveMembership(ctx context.Context, collectionID, trackID string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM collection_tracks WHERE collection_id = ? AND track_id = ?`, collectionID, trackID)
	return database.CheckWrite(result, err, "delete collection membership", "Track is not in this collection")
}
