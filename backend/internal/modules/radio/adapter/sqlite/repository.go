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
	err := r.q.QueryRowContext(ctx, `SELECT id, name, stream_url, created_at FROM radio_stations WHERE id = ?`, id).
		Scan(&stored.ID, &stored.Name, &stored.StreamURL, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Radio station not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get radio station by ID: %w", err)
	}
	stored.CreatedAt = time.Unix(0, createdAt).UTC()
	return domain.RestoreRadioStation(stored), nil
}

func (r *Repository) List(ctx context.Context) ([]*domain.RadioStation, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT id, name, stream_url, created_at FROM radio_stations ORDER BY created_at DESC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query radio stations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var stations []*domain.RadioStation
	for rows.Next() {
		var stored domain.StoredRadioStation
		var createdAt int64
		if err := rows.Scan(&stored.ID, &stored.Name, &stored.StreamURL, &createdAt); err != nil {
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
	result, err := r.q.ExecContext(ctx, `UPDATE radio_stations SET name = ?, stream_url = ? WHERE id = ?`,
		station.Name(), station.StreamURL(), station.ID())
	return checkWrite(result, err, "update radio station")
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.q.ExecContext(ctx, `DELETE FROM radio_stations WHERE id = ?`, id)
	return checkWrite(result, err, "delete radio station")
}

func checkWrite(result sql.Result, err error, operation string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s rows: %w", operation, err)
	}
	if count == 0 {
		return apperr.ResourceNotFound.New("Radio station not found")
	}
	return nil
}
