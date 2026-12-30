package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/collection/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Repository stores Collections in SQLite.
type Repository struct {
	db database.Executor
}

var _ repository.Repository = (*Repository)(nil)

func NewRepository(db database.Executor) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, c *domain.Collection) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO collections (id, name, description, type, cover_file_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, c.ID(), c.Name(), c.Description(), c.Type(), c.CoverFileID(),
		c.CreatedAt().UnixNano(), c.UpdatedAt().UnixNano())
	if err != nil {
		return fmt.Errorf("insert collection: %w", err)
	}
	return nil
}

func (r *Repository) UpdateDetails(ctx context.Context, c *domain.Collection) error {
	result, err := r.db.ExecContext(ctx, `UPDATE collections SET name = ?, description = ?, type = ?, updated_at = ? WHERE id = ?`,
		c.Name(), c.Description(), c.Type(), c.UpdatedAt().UnixNano(), c.ID())
	return checkWrite(result, err, "update collection details")
}

func (r *Repository) UpdateCover(ctx context.Context, c *domain.Collection) error {
	result, err := r.db.ExecContext(ctx, `UPDATE collections SET cover_file_id = ?, updated_at = ? WHERE id = ?`,
		c.CoverFileID(), c.UpdatedAt().UnixNano(), c.ID())
	return checkWrite(result, err, "update collection cover")
}

// Delete relies on the foreign key cascade to remove Memberships.
func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, id)
	return checkWrite(result, err, "delete collection")
}

// checkWrite reports a missing Collection when a write changed no row.
func checkWrite(result sql.Result, err error, operation string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s rows: %w", operation, err)
	}
	if count == 0 {
		return apperr.ResourceNotFound.New("Collection not found")
	}
	return nil
}

const collectionColumns = `id, name, description, type, cover_file_id, created_at, updated_at`

const selectCollection = `SELECT ` + collectionColumns + ` FROM collections`

type scanner interface{ Scan(dest ...any) error }

func scanCollection(row scanner) (*domain.Collection, error) {
	var stored domain.StoredCollection
	var createdAt, updatedAt int64
	if err := row.Scan(&stored.ID, &stored.Name, &stored.Description, &stored.Type, &stored.CoverFileID, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	stored.CreatedAt = time.Unix(0, createdAt).UTC()
	stored.UpdatedAt = time.Unix(0, updatedAt).UTC()
	return domain.RestoreCollection(stored)
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Collection, error) {
	collection, err := scanCollection(r.db.QueryRowContext(ctx, selectCollection+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "Collection not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get collection by ID: %w", err)
	}
	return collection, nil
}

func (r *Repository) List(ctx context.Context) ([]*domain.Collection, error) {
	rows, err := r.db.QueryContext(ctx, selectCollection+` ORDER BY created_at DESC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query collections: %w", err)
	}
	defer func() { _ = rows.Close() }()
	collections := []*domain.Collection{}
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
