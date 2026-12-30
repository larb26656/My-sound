package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/repository"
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
