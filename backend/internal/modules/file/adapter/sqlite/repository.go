// Package sqlite implements File metadata persistence.
package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/larb26656/plot/backend/internal/modules/file/domain"
	"github.com/larb26656/plot/backend/internal/modules/file/repository"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

type Repository struct{ db *database.Pool }

func NewRepository(db *database.Pool) *Repository { return &Repository{db: db} }
func (r *Repository) Create(ctx context.Context, v repository.Record) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,validator_id,byte_limit,created_at,confirmation_deadline) VALUES(?,?,?,?,?,?,?,?,?)`, v.ID, v.Bucket, v.Key, v.OriginalName, v.Allowed, v.Validator, v.Limit, v.Created, v.Deadline)
	return err
}

func (r *Repository) UploadAccess(ctx context.Context, id string) (limit int64, state domain.State, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT byte_limit,state FROM files WHERE id=?`, id).Scan(&limit, &state)
	return limit, state, translateNotFound(err)
}

func (r *Repository) Verification(ctx context.Context, id string) (v repository.Verification, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT state,allowed_media_types,validator_id,rejection_reason,verified_media_type,actual_size,confirmation_deadline FROM files WHERE id=?`, id).Scan(&v.State, &v.Allowed, &v.Validator, &v.Reason, &v.Media, &v.Size, &v.Deadline)
	return v, translateNotFound(err)
}

func (r *Repository) Reject(ctx context.Context, id, reason string) (bool, error) {
	v, e := r.db.ExecContext(ctx, `UPDATE files SET state='rejected', rejection_reason=? WHERE id=? AND state='pending'`, reason, id)
	if e != nil {
		return false, e
	}
	n, e := v.RowsAffected()
	return n > 0, e
}

func (r *Repository) Confirm(ctx context.Context, id, media string, size, now int64) (bool, error) {
	v, e := r.db.ExecContext(ctx, `UPDATE files SET state='ready',verified_media_type=?,actual_size=? WHERE id=? AND state='pending' AND confirmation_deadline>?`, media, size, id, now)
	if e != nil {
		return false, e
	}
	n, e := v.RowsAffected()
	return n > 0, e
}

func (r *Repository) State(ctx context.Context, id string) (v domain.State, e error) {
	e = r.db.QueryRowContext(ctx, `SELECT state FROM files WHERE id=?`, id).Scan(&v)
	return v, translateNotFound(e)
}

func (r *Repository) ReadPolicy(ctx context.Context, id string) (bucket domain.Bucket, state domain.State, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT bucket,state FROM files WHERE id=?`, id).Scan(&bucket, &state)
	return bucket, state, translateNotFound(err)
}

func (r *Repository) ReadAccess(ctx context.Context, id string, bucket domain.Bucket) (media string, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT verified_media_type FROM files WHERE id=? AND bucket=? AND state='ready'`, id, bucket).Scan(&media)
	return media, translateNotFound(err)
}

func (r *Repository) Renewal(ctx context.Context, id string) (state domain.State, deadline int64, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT state, confirmation_deadline FROM files WHERE id = ?`, id).Scan(&state, &deadline)
	return state, deadline, translateNotFound(err)
}

const condition = `(f.state = 'rejected' OR (f.state = 'pending' AND f.confirmation_deadline <= ?))`

func translateNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func (r *Repository) Candidates(ctx context.Context, pendingDeadline int64) ([]repository.Candidate, error) {
	rows, e := r.db.QueryContext(ctx, `SELECT f.id, f.state, f.confirmation_deadline FROM files f WHERE `+condition, pendingDeadline)
	if e != nil {
		return nil, e
	}
	defer func() { _ = rows.Close() }()
	var out []repository.Candidate
	for rows.Next() {
		var c repository.Candidate
		if e = rows.Scan(&c.ID, &c.State, &c.Deadline); e != nil {
			return nil, e
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repository) Eligible(ctx context.Context, id string, pendingDeadline int64) (bool, error) {
	var n int
	e := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM files f WHERE f.id = ? AND `+condition, id, pendingDeadline).Scan(&n)
	return n > 0, e
}

func (r *Repository) Delete(ctx context.Context, id, state string) error {
	_, e := r.db.ExecContext(ctx, `DELETE FROM files WHERE id = ? AND state = ?`, id, state)
	return e
}

var _ repository.Repository = (*Repository)(nil)
