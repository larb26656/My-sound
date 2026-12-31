package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

// Repository persists File metadata in SQLite.
type Repository struct{ q database.Executor }

func NewRepository(db database.Executor) *Repository { return &Repository{q: db} }

var _ repository.Repository = (*Repository)(nil)

const columns = `id, bucket, object_key, original_name, allowed_media_types, validator_id, byte_limit, state, created_at, confirmation_deadline, verified_media_type, actual_size, rejection_reason`

func (r *Repository) Create(ctx context.Context, file *domain.File) error {
	if file == nil || file.State != domain.Pending {
		return apperr.InvalidInput.New("A pending file is required")
	}
	if err := validateStoredFile(file); err != nil {
		return apperr.InvalidInput.Wrap(err, "Invalid file details")
	}
	mediaTypes, err := json.Marshal(file.AllowedMediaTypes)
	if err != nil {
		return fmt.Errorf("encode allowed media types: %w", err)
	}
	_, err = r.q.ExecContext(ctx, `INSERT INTO files (`+columns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, file.ID, file.Bucket, file.ObjectKey, file.OriginalName, string(mediaTypes), file.ValidatorID, file.ByteLimit, file.State, file.CreatedAt.UnixNano(), file.ConfirmationDeadline.UnixNano(), file.VerifiedMediaType, file.ActualSize, file.RejectionReason)
	if database.IsUniqueConstraintViolation(err, "files.bucket", "files.object_key") {
		return apperr.ResourceConflict.Wrap(err, "File location is already reserved")
	}
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	return nil
}

type scanner interface{ Scan(dest ...any) error }

func scanFile(row scanner) (*domain.File, error) {
	var stored domain.File
	var mediaTypes string
	var created, deadline int64
	err := row.Scan(&stored.ID, &stored.Bucket, &stored.ObjectKey, &stored.OriginalName, &mediaTypes, &stored.ValidatorID, &stored.ByteLimit, &stored.State, &created, &deadline, &stored.VerifiedMediaType, &stored.ActualSize, &stored.RejectionReason)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(mediaTypes), &stored.AllowedMediaTypes); err != nil {
		return nil, fmt.Errorf("decode allowed media types: %w", err)
	}
	stored.CreatedAt, stored.ConfirmationDeadline = time.Unix(0, created).UTC(), time.Unix(0, deadline).UTC()
	err = validateStoredFile(&stored)
	if err != nil {
		return nil, fmt.Errorf("restore stored file: %w", err)
	}
	return &stored, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.File, error) {
	file, err := scanFile(r.q.QueryRowContext(ctx, `SELECT `+columns+` FROM files WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "File not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get file by ID: %w", err)
	}
	return file, nil
}

func (r *Repository) GetByLocation(ctx context.Context, bucket, objectKey string) (*domain.File, error) {
	file, err := scanFile(r.q.QueryRowContext(ctx, `SELECT `+columns+` FROM files WHERE bucket = ? AND object_key = ?`, bucket, objectKey))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.Wrap(err, "File not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get file by location: %w", err)
	}
	return file, nil
}

func (r *Repository) ListByBuckets(ctx context.Context, buckets []string) ([]*domain.File, error) {
	if len(buckets) == 0 {
		return nil, apperr.InvalidInput.New("At least one bucket is required")
	}
	placeholders := make([]string, len(buckets))
	args := make([]any, len(buckets))
	for i, bucket := range buckets {
		placeholders[i] = "?"
		args[i] = bucket
	}
	rows, err := r.q.QueryContext(ctx, `SELECT `+columns+` FROM files WHERE bucket IN (`+strings.Join(placeholders, ",")+`) ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list files by bucket: %w", err)
	}
	defer func() { _ = rows.Close() }()
	files := make([]*domain.File, 0)
	for rows.Next() {
		file, err := scanFile(rows)
		if err != nil {
			return nil, fmt.Errorf("scan file: %w", err)
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read files by bucket: %w", err)
	}
	return files, nil
}

func (r *Repository) UpdateLocation(ctx context.Context, file *domain.File) error {
	if file == nil {
		return apperr.InvalidInput.New("A file is required")
	}
	if err := validateStoredFile(file); err != nil {
		return apperr.InvalidInput.Wrap(err, "Invalid file details")
	}
	result, err := r.q.ExecContext(ctx, `UPDATE files SET bucket = ?, object_key = ? WHERE id = ?`, file.Bucket, file.ObjectKey, file.ID)
	if database.IsUniqueConstraintViolation(err, "files.bucket", "files.object_key") {
		return apperr.ResourceConflict.Wrap(err, "File location is already reserved")
	}
	return database.CheckWrite(result, err, "update file location", "File not found")
}

func (r *Repository) UpdateState(ctx context.Context, file *domain.File) error {
	if file == nil || (file.State != domain.Ready && file.State != domain.Rejected && file.State != domain.Deleted) {
		return apperr.InvalidInput.New("A ready, rejected or deleted file is required")
	}
	if err := validateStoredFile(file); err != nil {
		return apperr.InvalidInput.Wrap(err, "Invalid file details")
	}
	previous := domain.Pending
	if file.State == domain.Deleted {
		previous = domain.Ready
	}
	result, err := r.q.ExecContext(ctx, `UPDATE files SET state = ?, object_key = ?, verified_media_type = ?, actual_size = ?, rejection_reason = ? WHERE id = ? AND state = ?`, file.State, file.ObjectKey, file.VerifiedMediaType, file.ActualSize, file.RejectionReason, file.ID, previous)
	if database.IsUniqueConstraintViolation(err, "files.bucket", "files.object_key") {
		return apperr.ResourceConflict.Wrap(err, "File location is already reserved")
	}
	n, err := database.AffectedRows(result, err, "update file state")
	if err != nil {
		return err
	}
	if n == 0 {
		_, err := r.GetByID(ctx, file.ID)
		if err != nil {
			return err
		}
		if previous == domain.Ready {
			return apperr.ResourceConflict.New("Only a ready file can be deleted")
		}
		return domain.ErrFileNotPending.New("Only a pending file can be updated")
	}
	return nil
}

func (r *Repository) ListCleanupCandidates(ctx context.Context, pendingBefore time.Time, afterID string, limit int) ([]*domain.File, error) {
	if limit <= 0 {
		return nil, apperr.InvalidInput.New("Cleanup limit must be positive")
	}
	rows, err := r.q.QueryContext(ctx, `SELECT `+columns+` FROM files WHERE id > ? AND (state = ? OR (state = ? AND confirmation_deadline <= ?)) ORDER BY id LIMIT ?`, afterID, domain.Rejected, domain.Pending, pendingBefore.UnixNano(), limit)
	if err != nil {
		return nil, fmt.Errorf("list cleanup candidates: %w", err)
	}
	defer func() { _ = rows.Close() }()
	files := make([]*domain.File, 0)
	for rows.Next() {
		file, err := scanFile(rows)
		if err != nil {
			return nil, fmt.Errorf("scan cleanup candidate: %w", err)
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read cleanup candidates: %w", err)
	}
	return files, nil
}

func (r *Repository) DeleteExpired(ctx context.Context, id string, pendingBefore, rejectedBefore time.Time) error {
	result, err := r.q.ExecContext(ctx, `DELETE FROM files WHERE id = ? AND ((state = ? AND confirmation_deadline <= ?) OR (state = ? AND confirmation_deadline <= ?))`, id, domain.Pending, pendingBefore.UnixNano(), domain.Rejected, rejectedBefore.UnixNano())
	n, err := database.AffectedRows(result, err, "delete expired file")
	if err != nil {
		return err
	}
	if n == 0 {
		_, err := r.GetByID(ctx, id)
		if err != nil {
			return err
		}
		return apperr.ResourceConflict.New("File is not eligible for deletion")
	}
	return nil
}
