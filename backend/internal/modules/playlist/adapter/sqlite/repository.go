package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

type Repository struct{ db database.Executor }

func NewRepository(db database.Executor) *Repository { return &Repository{db: db} }
func (r *Repository) Create(ctx context.Context, p *model.Playlist) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO playlists(id,name,description,created_at,updated_at) VALUES(?,?,?,?,?)`, p.ID, p.Name, p.Description, p.CreatedAt.UnixNano(), p.UpdatedAt.UnixNano())
	return err
}

func (r *Repository) Get(ctx context.Context, id string) (*model.Playlist, error) {
	p := &model.Playlist{TrackIDs: []string{}}
	var created, updated int64
	err := r.db.QueryRowContext(ctx, `SELECT id,name,description,created_at,updated_at,cover_file_id FROM playlists WHERE id=?`, id).Scan(&p.ID, &p.Name, &p.Description, &created, &updated, &p.CoverFileID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.New("Playlist not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get playlist: %w", err)
	}
	p.CreatedAt = time.Unix(0, created).UTC()
	p.UpdatedAt = time.Unix(0, updated).UTC()
	rows, err := r.db.QueryContext(ctx, `SELECT track_id FROM playlist_tracks WHERE playlist_id=? ORDER BY position,track_id`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var trackID string
		if err = rows.Scan(&trackID); err != nil {
			return nil, err
		}
		p.TrackIDs = append(p.TrackIDs, trackID)
	}
	return p, rows.Err()
}

func (r *Repository) ListAll(ctx context.Context) ([]*model.Playlist, error) {
	return r.list(ctx, nil, 0)
}

func (r *Repository) List(ctx context.Context, position *repository.PlaylistListCursor, limit int) ([]*model.Playlist, error) {
	return r.list(ctx, position, limit)
}

func (r *Repository) list(ctx context.Context, position *repository.PlaylistListCursor, limit int) ([]*model.Playlist, error) {
	query := `SELECT id,name,description,created_at,updated_at,cover_file_id FROM playlists`
	args := []any{}
	if position != nil {
		query += ` WHERE (created_at < ? OR (created_at = ? AND id > ?))`
		args = append(args, position.CreatedAt, position.CreatedAt, position.ID)
	}
	query += ` ORDER BY created_at DESC,id ASC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []*model.Playlist{}
	for rows.Next() {
		p := &model.Playlist{}
		var a, b int64
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &a, &b, &p.CoverFileID); err != nil {
			return nil, err
		}
		p.CreatedAt = time.Unix(0, a).UTC()
		p.UpdatedAt = time.Unix(0, b).UTC()
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *Repository) Save(ctx context.Context, p *model.Playlist) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE playlists SET name=?,description=?,updated_at=?,cover_file_id=? WHERE id=?`, p.Name, p.Description, p.UpdatedAt.UnixNano(), p.CoverFileID, p.ID); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM playlist_tracks WHERE playlist_id=? AND track_id NOT IN (SELECT value FROM json_each(?))`, p.ID, jsonIDs(p.TrackIDs)); err != nil {
		return err
	}
	for i, id := range p.TrackIDs {
		if _, err := r.db.ExecContext(ctx, `INSERT INTO playlist_tracks(playlist_id,track_id,position,added_at) VALUES(?,?,?,?) ON CONFLICT(playlist_id,track_id) DO UPDATE SET position=excluded.position`, p.ID, id, i, p.UpdatedAt.UnixNano()); err != nil {
			return fmt.Errorf("save playlist track: %w", err)
		}
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM playlists WHERE id=?`, id)
	return database.CheckWrite(result, err, "delete playlist", "Playlist not found")
}

func jsonIDs(ids []string) string { b, _ := json.Marshal(ids); return string(b) }
