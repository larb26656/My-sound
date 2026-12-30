package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	trackrepo "github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// TrackViews reads combined Track views from SQLite.
type TrackViews struct {
	q database.Executor
}

var _ repository.TrackViews = (*TrackViews)(nil)

func NewTrackViews(db database.Executor) *TrackViews { return &TrackViews{q: db} }

const trackViewColumns = `tracks.id, tracks.title, tracks.artist, tracks.cover_key, tracks.audio_key,
		tracks.duration_seconds, tracks.state, tracks.created_at, tracks.updated_at, tracks.audio_file_id, tracks.cover_file_id,
		collections.id, collections.name, collections.type, collections.cover_file_id`

const trackViewFrom = ` FROM tracks
		LEFT JOIN collection_tracks ON collection_tracks.track_id = tracks.id
		LEFT JOIN collections ON collections.id = collection_tracks.collection_id`

func (r *TrackViews) GetByID(ctx context.Context, id string) (repository.TrackView, error) {
	view, err := scanTrackView(r.q.QueryRowContext(ctx, `SELECT `+trackViewColumns+trackViewFrom+` WHERE tracks.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return repository.TrackView{}, apperr.ResourceNotFound.Wrap(err, "Track not found")
	}
	if err != nil {
		return repository.TrackView{}, fmt.Errorf("get track view: %w", err)
	}
	return view, nil
}

func (r *TrackViews) List(ctx context.Context, position *trackrepo.TrackListCursor, limit int) ([]repository.TrackView, error) {
	query := `SELECT ` + trackViewColumns + trackViewFrom
	args := []any{}
	if position != nil {
		query += ` WHERE (tracks.created_at < ? OR (tracks.created_at = ? AND tracks.id > ?))`
		args = append(args, position.CreatedAt, position.CreatedAt, position.ID)
	}
	query += ` ORDER BY tracks.created_at DESC, tracks.id ASC LIMIT ?`
	args = append(args, limit)
	return r.queryViews(ctx, query, args...)
}

func (r *TrackViews) ListByIDs(ctx context.Context, ids []string) ([]repository.TrackView, error) {
	if len(ids) == 0 {
		return []repository.TrackView{}, nil
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("encode track IDs: %w", err)
	}
	return r.queryViews(ctx, `SELECT `+trackViewColumns+trackViewFrom+` WHERE tracks.id IN (SELECT value FROM json_each(?))`, string(encoded))
}

func (r *TrackViews) queryViews(ctx context.Context, query string, args ...any) ([]repository.TrackView, error) {
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list track views: %w", err)
	}
	defer func() { _ = rows.Close() }()
	views := make([]repository.TrackView, 0)
	for rows.Next() {
		view, err := scanTrackView(rows)
		if err != nil {
			return nil, fmt.Errorf("scan track view: %w", err)
		}
		views = append(views, view)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate track views: %w", err)
	}
	return views, nil
}

type rowScanner interface{ Scan(dest ...any) error }

func scanTrackView(row rowScanner) (repository.TrackView, error) {
	var stored domain.StoredTrack
	var state domain.State
	var cover, audioFile, coverFile sql.NullString
	var createdAt, updatedAt int64
	var duration int
	var collectionID, collectionName, collectionType, collectionCover sql.NullString
	if err := row.Scan(&stored.ID, &stored.Title, &stored.Artist, &cover, &stored.AudioKey,
		&duration, &state, &createdAt, &updatedAt, &audioFile, &coverFile,
		&collectionID, &collectionName, &collectionType, &collectionCover); err != nil {
		return repository.TrackView{}, err
	}
	var fileID *string
	if audioFile.Valid {
		fileID = &audioFile.String
	}
	stored.State, stored.AudioFileID, stored.DurationSeconds = state, fileID, duration
	if cover.Valid {
		stored.CoverKey = &cover.String
	}
	if coverFile.Valid {
		stored.CoverFileID = &coverFile.String
	}
	stored.CreatedAt = time.Unix(0, createdAt).UTC()
	stored.UpdatedAt = time.Unix(0, updatedAt).UTC()
	track, err := domain.RestoreTrack(stored)
	if err != nil {
		return repository.TrackView{}, fmt.Errorf("restore track: %w", err)
	}
	view := repository.TrackView{Track: track}
	if collectionID.Valid {
		view.Collection = &repository.TrackCollection{ID: collectionID.String, Name: collectionName.String, Type: collectionType.String}
		if collectionCover.Valid {
			coverID := collectionCover.String
			view.Collection.CoverFileID = &coverID
		}
	}
	return view, nil
}
