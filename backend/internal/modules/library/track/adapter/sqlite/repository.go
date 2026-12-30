package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Repository stores tracks in SQLite.
type Repository struct {
	q database.Executor
}

var _ repository.Repository = (*Repository)(nil)

func NewRepository(db database.Executor) *Repository { return &Repository{q: db} }

func (r *Repository) Create(ctx context.Context, track *domain.Track) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO tracks
		(id, title, artist, cover_key, audio_key, duration_seconds, state, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, track.ID(), track.Title(), track.Artist(),
		track.CoverKey(), track.AudioKey(), track.DurationSeconds(), track.State(),
		track.CreatedAt().UTC().UnixNano(), track.UpdatedAt().UTC().UnixNano())
	if err != nil {
		return fmt.Errorf("create track: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Track, error) {
	track, err := scanTrack(r.q.QueryRowContext(ctx, `SELECT `+trackColumns+` FROM tracks WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Track not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	return track, nil
}

func (r *Repository) UpdateMetadata(ctx context.Context, track *domain.Track) error {
	result, err := r.q.ExecContext(ctx, `UPDATE tracks SET title = ?, artist = ?, updated_at = ? WHERE id = ?`,
		track.Title(), track.Artist(), track.UpdatedAt().UTC().UnixNano(), track.ID())
	return database.CheckWrite(result, err, "update track metadata", "Track not found")
}

func (r *Repository) UpdateState(ctx context.Context, track *domain.Track) error {
	result, err := r.q.ExecContext(ctx, `UPDATE tracks SET state = ?, audio_file_id = ?, duration_seconds = ?, updated_at = ? WHERE id = ?`, track.State(), track.AudioFileID(), track.DurationSeconds(), track.UpdatedAt().UTC().UnixNano(), track.ID())
	return database.CheckWrite(result, err, "update track state", "Track not found")
}

func (r *Repository) UpdateCover(ctx context.Context, track *domain.Track) error {
	result, err := r.q.ExecContext(ctx, `UPDATE tracks SET cover_file_id = ?, cover_key = NULL, updated_at = ? WHERE id = ?`, track.CoverFileID(), track.UpdatedAt().UTC().UnixNano(), track.ID())
	return database.CheckWrite(result, err, "update track cover", "Track not found")
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.q.ExecContext(ctx, `DELETE FROM tracks WHERE id = ?`, id)
	return database.CheckWrite(result, err, "delete track", "Track not found")
}

func (r *Repository) List(ctx context.Context, position *repository.TrackListCursor, limit int) ([]*domain.Track, error) {
	query := `SELECT ` + trackColumns + ` FROM tracks`
	args := []any{}
	if position != nil {
		query += ` WHERE (created_at < ? OR (created_at = ? AND id > ?))`
		args = append(args, position.CreatedAt, position.CreatedAt, position.ID)
	}
	query += ` ORDER BY created_at DESC, id ASC LIMIT ?`
	args = append(args, limit)
	return r.queryTracks(ctx, query, args...)
}

func (r *Repository) ListByIDs(ctx context.Context, ids []string) ([]*domain.Track, error) {
	encoded, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("encode track IDs: %w", err)
	}
	return r.queryTracks(ctx, `SELECT `+trackColumns+` FROM tracks WHERE id IN (SELECT value FROM json_each(?))`, string(encoded))
}

func (r *Repository) queryTracks(ctx context.Context, query string, args ...any) ([]*domain.Track, error) {
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tracks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	tracks := make([]*domain.Track, 0)
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return nil, fmt.Errorf("scan track: %w", err)
		}
		tracks = append(tracks, track)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tracks: %w", err)
	}
	return tracks, nil
}
