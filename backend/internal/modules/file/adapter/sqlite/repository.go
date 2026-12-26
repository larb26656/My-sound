// Package sqlite implements File metadata persistence.
package sqlite

import (
	"context"

	"github.com/larb26656/plot/backend/internal/modules/file/domain"
	"github.com/larb26656/plot/backend/internal/modules/file/repository"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

type Repository struct{ db *database.Pool }

func NewRepository(db *database.Pool) *Repository { return &Repository{db: db} }
func (r *Repository) Create(ctx context.Context, v repository.Record, token string, expires int64) error {
	return r.db.WithinTransaction(ctx, func(ctx context.Context) error {
		_, err := r.db.ExecContext(ctx, `INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,validator_id,byte_limit,created_at,confirmation_deadline) VALUES(?,?,?,?,?,?,?,?,?)`, v.ID, v.Bucket, v.Key, v.OriginalName, v.Allowed, v.Validator, v.Limit, v.Created, v.Deadline)
		if err != nil {
			return err
		}
		return r.AddPut(ctx, token, v.ID, expires)
	})
}

func (r *Repository) PutAccess(ctx context.Context, id, token string) (limit, expires int64, state domain.State, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT f.byte_limit,t.expires_at,f.state FROM files f JOIN file_put_tokens t ON t.file_id=f.id WHERE f.id=? AND t.token=?`, id, token).Scan(&limit, &expires, &state)
	return
}

func (r *Repository) Verification(ctx context.Context, id string) (v repository.Verification, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT state,allowed_media_types,validator_id,rejection_reason,verified_media_type,actual_size,confirmation_deadline FROM files WHERE id=?`, id).Scan(&v.State, &v.Allowed, &v.Validator, &v.Reason, &v.Media, &v.Size, &v.Deadline)
	return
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
	return
}

func (r *Repository) ReadPolicy(ctx context.Context, id string) (bucket domain.Bucket, state domain.State, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT bucket,state FROM files WHERE id=?`, id).Scan(&bucket, &state)
	return
}

func (r *Repository) AddGet(ctx context.Context, token, id string, expiry int64) error {
	_, e := r.db.ExecContext(ctx, `INSERT INTO file_get_tokens(token,file_id,expires_at) VALUES(?,?,?)`, token, id, expiry)
	return e
}

func (r *Repository) ReadAccess(ctx context.Context, id, token string, private bool) (media string, expiry int64, err error) {
	if private {
		err = r.db.QueryRowContext(ctx, `SELECT f.verified_media_type,t.expires_at FROM files f JOIN file_get_tokens t ON t.file_id=f.id WHERE f.id=? AND f.bucket='private' AND f.state='ready' AND t.token=?`, id, token).Scan(&media, &expiry)
	} else {
		err = r.db.QueryRowContext(ctx, `SELECT verified_media_type FROM files WHERE id=? AND bucket='public' AND state='ready'`, id).Scan(&media)
	}
	return
}

func (r *Repository) Renewal(ctx context.Context, id string) (state domain.State, deadline int64, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT state, confirmation_deadline FROM files WHERE id = ?`, id).Scan(&state, &deadline)
	return
}

func (r *Repository) AddPut(ctx context.Context, token, id string, expiry int64) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO file_put_tokens(token,file_id,expires_at) VALUES(?,?,?)`, token, id, expiry)
	return err
}

const condition = `(f.state = 'rejected' OR (f.state = 'pending' AND f.confirmation_deadline <= ? AND NOT EXISTS (SELECT 1 FROM file_put_tokens t WHERE t.file_id = f.id AND t.expires_at > ?)))`

func (r *Repository) Candidates(ctx context.Context, now int64) ([]repository.Candidate, error) {
	rows, e := r.db.QueryContext(ctx, `SELECT f.id, f.state, f.confirmation_deadline FROM files f WHERE `+condition, now, now)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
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

func (r *Repository) Eligible(ctx context.Context, id string, now int64) (bool, error) {
	var n int
	e := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM files f WHERE f.id = ? AND `+condition, id, now, now).Scan(&n)
	return n > 0, e
}

func (r *Repository) Delete(ctx context.Context, id, state string) error {
	_, e := r.db.ExecContext(ctx, `DELETE FROM files WHERE id = ? AND state = ?`, id, state)
	return e
}

var _ repository.Repository = (*Repository)(nil)
