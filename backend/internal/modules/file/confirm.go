package file

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"

	"github.com/larb26656/plot/backend/internal/platform/database"
)

// Validator inspects the stored bytes and returns the verified media type. An
// ErrInvalidContent result marks the File rejected; other errors are retryable.
type Validator func(context.Context, io.Reader) (string, error)

var ErrInvalidContent = errors.New("invalid file content")
var ErrTransactionBoundary = errors.New("file confirmation used at the wrong transaction boundary")
var ErrMissingObject = errors.New("uploaded object is missing")

// Rejection is a stable validation failure persisted with the File.
type Rejection struct{ Reason string }

func (r *Rejection) Error() string { return r.Reason }

// Verified represents content verified outside the attachment transaction.
// Its fields are private so only this service can issue confirmation evidence.
type Verified struct {
	id, mediaType string
	size          int64
}

// Verify validates the immutable uploaded object before the caller starts its
// attachment transaction. This ensures rejected content is recorded durably.
func (s *Service) Verify(ctx context.Context, id string) (Verified, error) {
	if database.InTransaction(ctx) {
		return Verified{}, ErrTransactionBoundary
	}
	var state, allowedJSON, validatorID, reason, media string
	var storedSize int64
	err := s.DB.QueryRowContext(ctx, `SELECT state,allowed_media_types,validator_id,rejection_reason,verified_media_type,actual_size FROM files WHERE id=?`, id).Scan(&state, &allowedJSON, &validatorID, &reason, &media, &storedSize)
	if errors.Is(err, sql.ErrNoRows) {
		return Verified{}, ErrNotFound
	}
	if err != nil {
		return Verified{}, err
	}
	if state == "rejected" {
		return Verified{}, &Rejection{Reason: reason}
	}
	if state == "ready" {
		return Verified{id: id, mediaType: media, size: storedSize}, nil
	}
	if state != "pending" {
		return Verified{}, ErrNotFound
	}
	f, err := os.Open(s.ObjectPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return Verified{}, ErrMissingObject
	}
	if err != nil {
		return Verified{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Verified{}, err
	}
	if !info.Mode().IsRegular() {
		return Verified{}, fmt.Errorf("file object is not regular")
	}
	var allowed []string
	if err = json.Unmarshal([]byte(allowedJSON), &allowed); err != nil {
		return Verified{}, err
	}
	if validatorID != "" {
		validator := s.validators[validatorID]
		if validator == nil {
			return Verified{}, fmt.Errorf("file validator %q is not registered", validatorID)
		}
		media, err = validator(ctx, f)
		if err != nil && !errors.Is(err, ErrInvalidContent) {
			return Verified{}, err
		}
	} else {
		var buf [512]byte
		n, readErr := io.ReadFull(f, buf[:])
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			return Verified{}, readErr
		}
		if n > 0 {
			media = http.DetectContentType(buf[:n])
		}
	}
	parsed, _, parseErr := mime.ParseMediaType(media)
	valid := err == nil && parseErr == nil && (validatorID != "" || parsed != "application/octet-stream")
	found := false
	for _, a := range allowed {
		if strings.EqualFold(a, parsed) {
			found = true
			break
		}
	}
	if !valid || !found {
		reason = "content does not match allowed media types"
		res, e := s.DB.ExecContext(ctx, `UPDATE files SET state='rejected', rejection_reason=? WHERE id=? AND state='pending'`, reason, id)
		if e != nil {
			return Verified{}, e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return Verified{}, e
		}
		if n == 0 {
			return s.Verify(ctx, id)
		}
		return Verified{}, &Rejection{Reason: reason}
	}
	return Verified{id: id, mediaType: parsed, size: info.Size()}, nil
}

// Confirm commits the ready transition in the caller's attachment transaction.
func (s *Service) Confirm(ctx context.Context, verified Verified) error {
	if !database.InTransaction(ctx) {
		return ErrTransactionBoundary
	}
	if verified.id == "" {
		return ErrInvalidPolicy
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE files SET state='ready',verified_media_type=?,actual_size=? WHERE id=? AND state='pending'`, verified.mediaType, verified.size, verified.id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	var state string
	err = s.DB.QueryRowContext(ctx, `SELECT state FROM files WHERE id=?`, verified.id).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if state == "ready" {
		return nil
	}
	return ErrInvalidContent
}
