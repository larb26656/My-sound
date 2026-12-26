package service_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	file "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestConfirmationAndAttachment(t *testing.T) {
	db := testkit.NewDatabase(t)
	s, err := newService(db, testFileConfig{Root: t.TempDir()})
	require.NoError(t, err)
	ctx := context.Background()
	_, err = db.ExecContext(ctx, `CREATE TABLE test_attachments (entity TEXT PRIMARY KEY, issued_file TEXT NOT NULL, attached_file TEXT)`)
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Public, Key: "track/1", OriginalName: "x.txt", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO test_attachments(entity,issued_file) VALUES ('track1',?)`, u.ID)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	verified, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	err = db.WithinTransaction(ctx, func(tx context.Context) error {
		if err := s.Confirm(tx, verified); err != nil {
			return err
		}
		_, err := db.ExecContext(tx, `UPDATE test_attachments SET attached_file=? WHERE entity='track1' AND issued_file=?`, u.ID, u.ID)
		return err
	})
	require.NoError(t, err)
	var state, media, attached string
	var size int64
	err = db.QueryRowContext(ctx, `SELECT f.state,f.verified_media_type,f.actual_size,a.attached_file FROM files f JOIN test_attachments a ON a.attached_file=f.id WHERE f.id=?`, u.ID).Scan(&state, &media, &size, &attached)
	require.NoError(t, err)
	require.Equal(t, "ready", state)
	require.Equal(t, "text/plain", media)
	require.EqualValues(t, 5, size)
	require.Equal(t, u.ID, attached)
}

func TestConfirmRollbackAndCallerAuthorization(t *testing.T) {
	db := testkit.NewDatabase(t)
	ctx := context.Background()
	root := t.TempDir()
	s, err := newService(db, testFileConfig{Root: root})
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `CREATE TABLE test_files (entity TEXT PRIMARY KEY, issued TEXT, attached TEXT)`)
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Private, Key: "track/2", OriginalName: "hello.txt", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO test_files(entity,issued) VALUES ('a',?),('b','other')`, u.ID)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	confirm := func(entity string, fail bool) error {
		var issued string
		if err := db.QueryRowContext(ctx, `SELECT issued FROM test_files WHERE entity=?`, entity).Scan(&issued); err != nil {
			return err
		}
		if issued != u.ID {
			return errors.New("wrong entity")
		}
		verified, err := s.Verify(ctx, u.ID)
		if err != nil {
			return err
		}
		return db.WithinTransaction(ctx, func(tx context.Context) error {
			if err := s.Confirm(tx, verified); err != nil {
				return err
			}
			if fail {
				return errors.New("attachment failed")
			}
			_, err := db.ExecContext(tx, `UPDATE test_files SET attached=? WHERE entity=?`, u.ID, entity)
			return err
		})
	}
	require.Error(t, confirm("b", false))
	require.Error(t, confirm("a", true))
	var state string
	err = db.QueryRowContext(ctx, `SELECT state FROM files WHERE id=?`, u.ID).Scan(&state)
	require.NoError(t, err)
	require.Equal(t, "pending", state)
	require.NoError(t, confirm("a", false))
	require.NoError(t, confirm("a", false))
}

func TestRejectedContentPersistsAndValidatorSurvivesRestart(t *testing.T) {
	db := testkit.NewDatabase(t)
	ctx := context.Background()
	root := t.TempDir()
	validator := func(_ context.Context, r io.Reader) (string, error) {
		b, err := io.ReadAll(r)
		if err != nil {
			return "", err
		}
		if string(b) != "valid" {
			return "", file.ErrInvalidContent
		}
		return "application/x-custom", nil
	}
	cfg := testFileConfig{Root: root, Validators: map[string]file.Validator{"custom": validator}}
	s, err := newService(db, cfg)
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Private, Key: "custom/1", OriginalName: "x", AllowedMediaTypes: []string{"application/x-custom"}, ValidatorID: "custom"})
	require.NoError(t, err)
	_, err = s.Verify(ctx, u.ID)
	require.ErrorIs(t, err, file.ErrMissingObject)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("bad")))
	require.Equal(t, http.StatusCreated, w.Code)
	s, err = newService(db, cfg)
	require.NoError(t, err)
	_, err = s.Verify(ctx, u.ID)
	var rejected *file.Rejection
	require.ErrorAs(t, err, &rejected)
	reason := rejected.Reason
	err = db.WithinTransaction(ctx, func(tx context.Context) error { return errors.New("attachment failed") })
	require.Error(t, err)
	_, err = s.Verify(ctx, u.ID)
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, reason, rejected.Reason)
	u, err = s.Start(ctx, file.StartRequest{Bucket: file.Private, Key: "custom/2", OriginalName: "x", AllowedMediaTypes: []string{"application/x-custom"}, ValidatorID: "custom"})
	require.NoError(t, err)
	w = httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("valid")))
	require.Equal(t, http.StatusCreated, w.Code)
	s, err = newService(db, cfg)
	require.NoError(t, err)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	err = db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, v) })
	require.NoError(t, err)
}

func TestConfirmationRequiresAttachmentTransaction(t *testing.T) {
	db := testkit.NewDatabase(t)
	ctx := context.Background()
	s, err := newService(db, testFileConfig{Root: t.TempDir()})
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Public, Key: "guard", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	require.Error(t, s.Confirm(ctx, v))
	err = db.WithinTransaction(ctx, func(tx context.Context) error { _, err := s.Verify(tx, u.ID); return err })
	require.Error(t, err)
}

func TestMissingRegisteredValidatorLeavesFilePending(t *testing.T) {
	db := testkit.NewDatabase(t)
	ctx := context.Background()
	root := t.TempDir()
	cfg := testFileConfig{Root: root, Validators: map[string]file.Validator{"binary": func(context.Context, io.Reader) (string, error) { return "application/octet-stream", nil }}}
	s, err := newService(db, cfg)
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Private, Key: "binary", OriginalName: "x", AllowedMediaTypes: []string{"application/octet-stream"}, ValidatorID: "binary"})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBuffer([]byte{0, 1, 2})))
	require.Equal(t, http.StatusCreated, w.Code)
	s, err = newService(db, testFileConfig{Root: root})
	require.NoError(t, err)
	_, err = s.Verify(ctx, u.ID)
	require.Error(t, err)
	s, err = newService(db, cfg)
	require.NoError(t, err)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	require.NoError(t, db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, v) }))
}

func TestConfirmationDeadline(t *testing.T) {
	db := testkit.NewDatabase(t)
	ctx := context.Background()
	now := time.Now()
	s, err := newService(db, testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Public, Key: "deadline", OriginalName: "x.txt", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	verified, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	now = now.Add(24 * time.Hour)
	_, err = s.Verify(ctx, u.ID)
	require.Error(t, err)
	err = db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, verified) })
	require.Error(t, err)
}
