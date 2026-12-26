package service_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	file "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestPublicReadRequiresReadyAndSupportsRanges(t *testing.T) {
	db := testkit.NewDatabase(t)
	s, err := newService(db, testFileConfig{Root: t.TempDir()})
	require.NoError(t, err)
	ctx := context.Background()
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Public, Key: "public", OriginalName: "x.txt", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.Handle("/media/", s)
	read := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/media/public/"+u.ID, nil)
		req.Header.Set("Range", "bytes=1-3")
		mux.ServeHTTP(w, req)
		return w
	}
	require.Equal(t, http.StatusNotFound, read().Code)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	require.Equal(t, http.StatusNotFound, read().Code)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	require.NoError(t, db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, v) }))
	url, err := s.PublicURL(ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, "/media/public/"+u.ID, url)
	w = read()
	require.Equal(t, http.StatusPartialContent, w.Code)
	require.Equal(t, "ell", w.Body.String())
	require.Equal(t, "text/plain", w.Header().Get("Content-Type"))
	require.Equal(t, "bytes 1-3/5", w.Header().Get("Content-Range"))
}

func TestPrivateReadRequiresValidGetCapability(t *testing.T) {
	db := testkit.NewDatabase(t)
	now := time.Now()
	ctx := context.Background()
	s, err := newService(db, testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }, MaxLifetime: time.Hour})
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Private, Key: "private", OriginalName: "x.txt", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.Handle("/media/", s)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	require.NoError(t, db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, v) }))
	_, err = s.PublicURL(ctx, u.ID)
	require.ErrorIs(t, err, file.ErrNotFound)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/public/"+u.ID, nil))
	require.Equal(t, http.StatusNotFound, w.Code)
	link, err := s.PresignGET(ctx, u.ID, 0)
	require.NoError(t, err)
	require.Equal(t, now.Add(15*time.Minute), link.ExpiresAt)
	req := httptest.NewRequest(http.MethodGet, link.URL, nil)
	req.Header.Set("Range", "bytes=2-4")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	require.Equal(t, http.StatusPartialContent, w.Code)
	require.Equal(t, "llo", w.Body.String())
	require.Equal(t, "text/plain", w.Header().Get("Content-Type"))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, link.URL+"bad", nil))
	require.Equal(t, http.StatusNotFound, w.Code)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, strings.Replace(link.URL, u.ID, "other", 1), nil))
	require.Equal(t, http.StatusNotFound, w.Code)
	_, err = s.PresignGET(ctx, u.ID, time.Hour+time.Second)
	require.ErrorIs(t, err, file.ErrInvalidPolicy)
	now = link.ExpiresAt
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, link.URL, nil))
	require.Equal(t, http.StatusNotFound, w.Code)
}

type expiryWriter struct {
	*httptest.ResponseRecorder
	expire func()
}

func (w *expiryWriter) Write(p []byte) (int, error) { w.expire(); return w.ResponseRecorder.Write(p) }

func TestPrivateCapabilitySurvivesRestartAndAdmissionOutlivesExpiry(t *testing.T) {
	db := testkit.NewDatabase(t)
	now := time.Now()
	ctx := context.Background()
	cfg := testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }}
	s, err := newService(db, cfg)
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Private, Key: "restart", OriginalName: "x.txt", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	_, err = s.PresignGET(ctx, u.ID, time.Minute)
	require.ErrorIs(t, err, file.ErrNotFound)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	require.NoError(t, db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, v) }))
	link, err := s.PresignGET(ctx, u.ID, time.Minute)
	require.NoError(t, err)
	s, err = newService(db, cfg)
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.Handle("/media/", s)
	admitted := &expiryWriter{ResponseRecorder: httptest.NewRecorder(), expire: func() { now = link.ExpiresAt }}
	mux.ServeHTTP(admitted, httptest.NewRequest(http.MethodGet, link.URL, nil))
	require.Equal(t, http.StatusOK, admitted.Code)
	require.Equal(t, "hello", admitted.Body.String())
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, link.URL, nil)
	req.Header.Set("Range", "bytes=0-1")
	mux.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotFound, w.Code)
}
