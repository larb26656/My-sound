package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Repository stores Collections in SQLite.
type Repository struct {
	db database.Executor
}

var _ repository.Repository = (*Repository)(nil)

func NewRepository(db database.Executor) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, c *model.Collection) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO collections (id, name, description, type, cover_file_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, c.ID, c.Name, c.Description, c.Type, c.CoverFileID,
		c.CreatedAt.UnixNano(), c.UpdatedAt.UnixNano())
	if err != nil {
		return fmt.Errorf("insert collection: %w", err)
	}
	return nil
}

func (r *Repository) UpdateDetails(ctx context.Context, c *model.Collection) error {
	result, err := r.db.ExecContext(ctx, `UPDATE collections SET name = ?, description = ?, type = ?, updated_at = ? WHERE id = ?`,
		c.Name, c.Description, c.Type, c.UpdatedAt.UnixNano(), c.ID)
	return database.CheckWrite(result, err, "update collection details", "Collection not found")
}

func (r *Repository) UpdateCover(ctx context.Context, c *model.Collection) error {
	result, err := r.db.ExecContext(ctx, `UPDATE collections SET cover_file_id = ?, updated_at = ? WHERE id = ?`,
		c.CoverFileID, c.UpdatedAt.UnixNano(), c.ID)
	return database.CheckWrite(result, err, "update collection cover", "Collection not found")
}

// Delete relies on the foreign key cascade to remove Memberships.
func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, id)
	return database.CheckWrite(result, err, "delete collection", "Collection not found")
}

const collectionColumns = `id, name, description, type, cover_file_id, created_at, updated_at`

const selectCollection = `SELECT ` + collectionColumns + ` FROM collections`

type scanner interface{ Scan(dest ...any) error }

func scanCollection(row scanner) (*model.Collection, error) {
	var stored model.Collection
	var createdAt, updatedAt int64
	if err := row.Scan(&stored.ID, &stored.Name, &stored.Description, &stored.Type, &stored.CoverFileID, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	stored.CreatedAt = time.Unix(0, createdAt).UTC()
	stored.UpdatedAt = time.Unix(0, updatedAt).UTC()
	if strings.TrimSpace(stored.ID) == "" {
		return nil, fmt.Errorf("invalid collection ID")
	}
	if stored.Type != model.Album && stored.Type != model.Show {
		return nil, fmt.Errorf("invalid collection type %q", stored.Type)
	}
	return &stored, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*model.Collection, error) {
	collection, err := scanCollection(r.db.QueryRowContext(ctx, selectCollection+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Collection not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get collection by ID: %w", err)
	}
	return collection, nil
}

func (r *Repository) ListAll(ctx context.Context) ([]*model.Collection, error) {
	return r.list(ctx, nil, 0)
}

func (r *Repository) List(ctx context.Context, position *repository.CollectionListCursor, limit int) ([]*model.Collection, error) {
	return r.list(ctx, position, limit)
}

func (r *Repository) list(ctx context.Context, position *repository.CollectionListCursor, limit int) ([]*model.Collection, error) {
	query := selectCollection
	args := []any{}
	if position != nil {
		query += ` WHERE (created_at < ? OR (created_at = ? AND id > ?))`
		args = append(args, position.CreatedAt, position.CreatedAt, position.ID)
	}
	query += ` ORDER BY created_at DESC, id ASC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query collections: %w", err)
	}
	defer func() { _ = rows.Close() }()
	collections := []*model.Collection{}
	for rows.Next() {
		collection, err := scanCollection(rows)
		if err != nil {
			return nil, fmt.Errorf("scan collection: %w", err)
		}
		collections = append(collections, collection)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read collections: %w", err)
	}
	return collections, nil
}
