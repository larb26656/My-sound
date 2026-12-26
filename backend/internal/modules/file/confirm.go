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

	fileapi "github.com/larb26656/plot/backend/internal/modules/file/api"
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

// Verified is evidence obtained from the File provider.
type Verified = fileapi.Verified

// Verify validates the immutable uploaded object before the caller starts its
// attachment transaction. This ensures rejected content is recorded durably.
func (s *Service) Verify(ctx context.Context, id string) (Verified, error) {
	if database.InTransaction(ctx) {
		return Verified{}, ErrTransactionBoundary
	}
	v, err := s.repo.Verification(ctx, id)
	state, allowedJSON, validatorID, reason, media := v.State, v.Allowed, v.Validator, v.Reason, v.Media
	storedSize, deadline := v.Size, v.Deadline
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
		return fileapi.NewVerified(id, media, storedSize, s.proof), nil
	}
	if state != "pending" {
		return Verified{}, ErrNotFound
	}
	if s.Now().UnixNano() >= deadline {
		return Verified{}, ErrUploadIneligible
	}
	f, err := s.storage.Open(id)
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
		updated, e := s.repo.Reject(ctx, id, reason)
		if e != nil {
			return Verified{}, e
		}
		if !updated {
			return s.Verify(ctx, id)
		}
		return Verified{}, &Rejection{Reason: reason}
	}
	return fileapi.NewVerified(id, parsed, info.Size(), s.proof), nil
}

// Confirm commits the ready transition in the caller's attachment transaction.
func (s *Service) Confirm(ctx context.Context, verified Verified) error {
	if !database.InTransaction(ctx) {
		return ErrTransactionBoundary
	}
	id, mediaType, size, valid := verified.Values(s.proof)
	if !valid || id == "" {
		return ErrInvalidPolicy
	}
	updated, err := s.repo.Confirm(ctx, id, mediaType, size, s.Now().UnixNano())
	if err != nil {
		return err
	}
	if updated {
		return nil
	}
	state, err := s.repo.State(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if state == "ready" {
		return nil
	}
	return ErrUploadIneligible
}
