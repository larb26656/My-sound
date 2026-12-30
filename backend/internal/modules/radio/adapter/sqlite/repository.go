package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Repository stores radio stations in SQLite.
type Repository struct {
	q database.Executor
}

var _ repository.Repository = (*Repository)(nil)

func NewRepository(db database.Executor) *Repository { return &Repository{q: db} }

func (r *Repository) Create(ctx context.Context, station *domain.RadioStation) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO radio_stations (id, name, stream_url, created_at) VALUES (?, ?, ?, ?)`,
		station.ID(), station.Name(), station.StreamURL(), station.CreatedAt().UTC().UnixNano())
	if err != nil {
		return fmt.Errorf("insert radio station: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.RadioStation, error) {
	var stored domain.StoredRadioStation
	var createdAt int64
	err := r.q.QueryRowContext(ctx, `SELECT id, name, stream_url, created_at, cover_file_id FROM radio_stations WHERE id = ?`, id).
		Scan(&stored.ID, &stored.Name, &stored.StreamURL, &createdAt, &stored.CoverFileID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Radio station not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get radio station by ID: %w", err)
	}
	stored.CreatedAt = time.Unix(0, createdAt).UTC()
	return domain.RestoreRadioStation(stored), nil
}

func (r *Repository) List(ctx context.Context, position *repository.RadioStationListCursor, limit int) ([]*domain.RadioStation, error) {
	query := `SELECT id, name, stream_url, created_at, cover_file_id FROM radio_stations`
	args := []any{}
	if position != nil {
		query += ` WHERE (created_at < ? OR (created_at = ? AND id > ?))`
		args = append(args, position.CreatedAt, position.CreatedAt, position.ID)
	}
	query += ` ORDER BY created_at DESC, id ASC LIMIT ?`
	args = append(args, limit)
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query radio stations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	stations := make([]*domain.RadioStation, 0)
	for rows.Next() {
		var stored domain.StoredRadioStation
		var createdAt int64
		if err := rows.Scan(&stored.ID, &stored.Name, &stored.StreamURL, &createdAt, &stored.CoverFileID); err != nil {
			return nil, fmt.Errorf("scan radio station: %w", err)
		}
		stored.CreatedAt = time.Unix(0, createdAt).UTC()
		stations = append(stations, domain.RestoreRadioStation(stored))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read radio stations: %w", err)
	}
	return stations, nil
}

func (r *Repository) Update(ctx context.Context, station *domain.RadioStation) error {
	result, err := r.q.ExecContext(ctx, `UPDATE radio_stations SET name = ?, stream_url = ?, cover_file_id = ? WHERE id = ?`,
		station.Name(), station.StreamURL(), station.CoverFileID(), station.ID())
	return database.CheckWrite(result, err, "update radio station", "Radio station not found")
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.q.ExecContext(ctx, `DELETE FROM radio_stations WHERE id = ?`, id)
	return database.CheckWrite(result, err, "delete radio station", "Radio station not found")
}
