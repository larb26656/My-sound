package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playback/model"
	"github.com/larb26656/My-sound/backend/internal/modules/playback/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

type Repository struct{ q database.Executor }

var _ repository.Repository = (*Repository)(nil)

func NewRepository(q database.Executor) *Repository { return &Repository{q: q} }
func (r *Repository) Get(ctx context.Context, trackID string) (*model.Progress, error) {
	var storedTrackID string
	var position int
	var updated int64
	err := r.q.QueryRowContext(ctx, `SELECT track_id, position_seconds, updated_at FROM playback_progress WHERE track_id = ?`, trackID).Scan(&storedTrackID, &position, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Playback progress not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get playback progress: %w", err)
	}
	p := &model.Progress{TrackID: storedTrackID, PositionSeconds: position, UpdatedAt: time.Unix(0, updated).UTC()}
	return p, nil
}

func (r *Repository) Latest(ctx context.Context) (*model.Progress, error) {
	var storedTrackID string
	var position int
	var updated int64
	err := r.q.QueryRowContext(ctx, `SELECT track_id, position_seconds, updated_at FROM playback_progress WHERE position_seconds > 0 ORDER BY updated_at DESC, track_id ASC LIMIT 1`).Scan(&storedTrackID, &position, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Playback progress not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get latest playback progress: %w", err)
	}
	p := &model.Progress{TrackID: storedTrackID, PositionSeconds: position, UpdatedAt: time.Unix(0, updated).UTC()}
	return p, nil
}

func (r *Repository) Upsert(ctx context.Context, p *model.Progress) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO playback_progress (track_id, position_seconds, updated_at) VALUES (?, ?, ?) ON CONFLICT(track_id) DO UPDATE SET position_seconds = excluded.position_seconds, updated_at = excluded.updated_at`, p.TrackID, p.PositionSeconds, p.UpdatedAt.UnixNano())
	if err != nil {
		return fmt.Errorf("upsert playback progress: %w", err)
	}
	return nil
}

func (r *Repository) KeepLatest(ctx context.Context, limit int) error {
	_, err := r.q.ExecContext(ctx, `DELETE FROM playback_progress WHERE track_id NOT IN (SELECT track_id FROM (SELECT track_id FROM playback_progress ORDER BY updated_at DESC, track_id ASC LIMIT ?))`, limit)
	if err != nil {
		return fmt.Errorf("keep latest playback progress: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, trackID string) error {
	result, err := r.q.ExecContext(ctx, `DELETE FROM playback_progress WHERE track_id = ?`, trackID)
	_, err = database.AffectedRows(result, err, "delete playback progress")
	return err
}
