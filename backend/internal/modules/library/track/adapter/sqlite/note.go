package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (r *Repository) GetNote(ctx context.Context, id string) (string, error) {
	var content string
	err := r.q.QueryRowContext(ctx, `SELECT content FROM track_notes WHERE track_id = ?`, id).Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get track note: %w", err)
	}
	return content, nil
}

func (r *Repository) SaveNote(ctx context.Context, id, content string) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO track_notes (track_id, content) VALUES (?, ?) ON CONFLICT(track_id) DO UPDATE SET content = excluded.content`, id, content)
	if err != nil {
		return fmt.Errorf("save track note: %w", err)
	}
	return nil
}
