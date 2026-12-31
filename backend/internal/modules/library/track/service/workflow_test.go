package service_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	filesvc "github.com/larb26656/My-sound/backend/internal/modules/file/service"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type workflow struct {
	t      *testing.T
	ctx    context.Context
	db     *database.Pool
	store  *filelocal.Store
	tracks *tracksvc.Service
	files  fileapi.Files
}

func newWorkflow(t *testing.T) workflow {
	t.Helper()
	db := testkit.NewDatabase(t)
	repo := filesqlite.NewRepository(db)
	buckets := map[string]bool{"public": true, "private": false}
	store, err := filelocal.NewWithLookups(t.TempDir(), filelocal.LookupFromRepository(repo, buckets), filelocal.LocationLookupFromRepository(repo, buckets), "")
	require.NoError(t, err)
	files, err := filesvc.New(repo, store, filesvc.Config{Buckets: buckets, Validators: map[string]filesvc.Validator{"cover-webp": filesvc.ValidateCover}})
	require.NoError(t, err)
	return workflow{t: t, ctx: context.Background(), db: db, store: store, tracks: tracksvc.New(tracksqlite.NewRepository(db), librarysqlite.NewTrackViews(db)).WithFiles(files, db), files: files}
}

func (f workflow) create() string {
	f.t.Helper()
	track, err := f.tracks.Create(f.ctx, tracksvc.CreateTrackInput{Title: "Song", Artist: "Artist"})
	require.NoError(f.t, err)
	return track.ID
}

func (f workflow) put(upload fileapi.Upload, data []byte) {
	f.t.Helper()
	u, err := url.Parse(upload.PutURL)
	require.NoError(f.t, err)
	w := httptest.NewRecorder()
	f.store.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.RequestURI(), bytes.NewReader(data)))
	require.Equal(f.t, http.StatusCreated, w.Code, w.Body.String())
}

func (f workflow) state(query string, args ...any) string {
	f.t.Helper()
	var value string
	require.NoError(f.t, f.db.QueryRowContext(f.ctx, query, args...).Scan(&value))
	return value
}

func (f workflow) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.db.ExecContext(f.ctx, query, args...)
	require.NoError(f.t, err)
}

func TestAudioConfirmationAndRollback(t *testing.T) {
	t.Run("foreign upload cannot be attached", func(t *testing.T) {
		f := newWorkflow(t)
		owner, other := f.create(), f.create()
		upload, err := f.tracks.StartAudioUpload(f.ctx, owner, "song.wav")
		require.NoError(t, err)
		_, err = f.tracks.ConfirmAudioUpload(f.ctx, owner, upload.FileID)
		require.Error(t, err)
		_, err = f.tracks.ConfirmAudioUpload(f.ctx, other, upload.FileID)
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.InvalidInput.Code, failure.Code)
		require.Equal(t, "pending", f.state(`SELECT state FROM files WHERE id=?`, upload.FileID))
		require.Equal(t, "draft", f.state(`SELECT state FROM tracks WHERE id=?`, other))
	})
	t.Run("failed attachment rolls back confirmation and remains retryable", func(t *testing.T) {
		f := newWorkflow(t)
		id := f.create()
		upload, err := f.tracks.StartAudioUpload(f.ctx, id, "song.wav")
		require.NoError(t, err)
		f.put(upload, testkit.ValidWAV())
		f.exec(`CREATE TRIGGER fail_audio BEFORE UPDATE ON tracks BEGIN SELECT RAISE(ABORT, 'failure'); END`)
		_, err = f.tracks.ConfirmAudioUpload(f.ctx, id, upload.FileID)
		require.Error(t, err)
		require.Equal(t, "pending", f.state(`SELECT state FROM files WHERE id=?`, upload.FileID))
		require.Equal(t, "draft", f.state(`SELECT state FROM tracks WHERE id=?`, id))
		f.exec(`DROP TRIGGER fail_audio`)
		track, err := f.tracks.ConfirmAudioUpload(f.ctx, id, upload.FileID)
		require.NoError(t, err)
		require.Equal(t, model.Ready, track.State)
		require.Equal(t, 1, track.DurationSeconds)
		require.Equal(t, upload.FileID, *track.AudioFileID)
		again, err := f.tracks.ConfirmAudioUpload(f.ctx, id, upload.FileID)
		require.NoError(t, err)
		require.Equal(t, track.AudioFileID, again.AudioFileID)
		require.Equal(t, track.DurationSeconds, again.DurationSeconds)
	})
	t.Run("invalid media is rejected but probe failure rolls back", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			content   []byte
			fileState string
		}{{"not audio", []byte("bad"), "rejected"}, {"empty WAV", testkit.EmptyWAV(), "pending"}} {
			t.Run(tc.name, func(t *testing.T) {
				f := newWorkflow(t)
				id := f.create()
				upload, err := f.tracks.StartAudioUpload(f.ctx, id, "bad.wav")
				require.NoError(t, err)
				f.put(upload, tc.content)
				_, err = f.tracks.ConfirmAudioUpload(f.ctx, id, upload.FileID)
				require.Error(t, err)
				require.Equal(t, tc.fileState, f.state(`SELECT state FROM files WHERE id=?`, upload.FileID))
				require.Equal(t, "draft", f.state(`SELECT state FROM tracks WHERE id=?`, id))
			})
		}
	})
}

func TestCoverReplacementAtomicity(t *testing.T) {
	f := newWorkflow(t)
	id := f.create()
	upload := func() fileapi.Upload {
		u, err := f.tracks.StartCoverUpload(f.ctx, id, "cover.webp")
		require.NoError(t, err)
		f.put(u, testkit.CoverWebPBytes(t))
		return u
	}
	first := upload()
	_, err := f.tracks.ConfirmCoverUpload(f.ctx, id, first.FileID)
	require.NoError(t, err)
	second := upload()
	f.exec(`CREATE TRIGGER fail_retirement BEFORE UPDATE ON files WHEN NEW.state='deleted' BEGIN SELECT RAISE(ABORT, 'failure'); END`)
	_, err = f.tracks.ConfirmCoverUpload(f.ctx, id, second.FileID)
	require.Error(t, err)
	require.Equal(t, first.FileID, f.state(`SELECT cover_file_id FROM tracks WHERE id=?`, id))
	require.Equal(t, "ready", f.state(`SELECT state FROM files WHERE id=?`, first.FileID))
	require.Equal(t, "pending", f.state(`SELECT state FROM files WHERE id=?`, second.FileID))
	f.exec(`DROP TRIGGER fail_retirement`)
	_, err = f.tracks.ConfirmCoverUpload(f.ctx, id, second.FileID)
	require.NoError(t, err)
	require.Equal(t, "deleted", f.state(`SELECT state FROM files WHERE id=?`, first.FileID))
	require.NoError(t, f.tracks.RemoveCover(f.ctx, id))
	require.Equal(t, "deleted", f.state(`SELECT state FROM files WHERE id=?`, second.FileID))
}

func TestViewResolutionFailureRollsBackWrites(t *testing.T) {
	for _, action := range []string{"create", "edit", "cover"} {
		t.Run(action, func(t *testing.T) {
			f := newWorkflow(t)
			id := f.create()
			var upload fileapi.Upload
			if action == "cover" {
				var err error
				upload, err = f.tracks.StartCoverUpload(f.ctx, id, "cover.webp")
				require.NoError(t, err)
				f.put(upload, testkit.CoverWebPBytes(t))
			}
			f.exec(`ALTER TABLE collection_tracks RENAME TO unavailable_collection_tracks`)
			var err error
			switch action {
			case "create":
				_, err = f.tracks.CreateView(f.ctx, tracksvc.CreateTrackInput{Title: "Other", Artist: "Artist"})
			case "edit":
				_, err = f.tracks.EditMetadataView(f.ctx, id, tracksvc.EditMetadataInput{Title: "Changed", Artist: "Artist"})
			case "cover":
				_, err = f.tracks.ConfirmCoverUploadView(f.ctx, id, upload.FileID)
			}
			require.Error(t, err)
			require.Equal(t, "1", f.state(`SELECT COUNT(*) FROM tracks`))
			require.Equal(t, "Song", f.state(`SELECT title FROM tracks WHERE id=?`, id))
			if action == "cover" {
				require.Equal(t, "pending", f.state(`SELECT state FROM files WHERE id=?`, upload.FileID))
				require.Equal(t, "", f.state(`SELECT COALESCE(cover_file_id,'') FROM tracks WHERE id=?`, id))
			}
		})
	}
}

func TestCombinedCoverOwnershipAcrossProviders(t *testing.T) {
	f := newWorkflow(t)
	id := f.create()
	collectionCover, err := f.files.StartUpload(f.ctx, fileapi.StartUploadInput{Bucket: "public", ObjectKey: "collections/album/cover/file", OriginalName: "cover.webp", AllowedMediaTypes: []string{"image/webp"}, ValidatorID: "cover-webp"})
	require.NoError(t, err)
	f.put(collectionCover, testkit.CoverWebPBytes(t))
	confirmation, err := f.files.Confirm(f.ctx, collectionCover.FileID)
	require.NoError(t, err)
	require.Empty(t, confirmation.RejectionReason)
	f.exec(`INSERT INTO collections(id,name,type,created_at,updated_at,cover_file_id) VALUES('album','Album','album',1,1,?)`, collectionCover.FileID)
	f.exec(`INSERT INTO collection_tracks(track_id,collection_id,position,added_at) VALUES(?,'album',0,1)`, id)
	fallback, err := f.tracks.GetByIDView(f.ctx, id)
	require.NoError(t, err)
	require.Nil(t, fallback.CoverURL)
	require.NotNil(t, fallback.DisplayCoverURL)
	playlist, err := f.tracks.PlaylistTracks(f.ctx, []string{id})
	require.NoError(t, err)
	require.Equal(t, fallback.DisplayCoverURL, playlist[0].DisplayCoverURL)
	require.Equal(t, "album", playlist[0].Collection.ID)
	collection, err := f.tracks.CollectionTracks(f.ctx, []string{id})
	require.NoError(t, err)
	require.Equal(t, fallback.DisplayCoverURL, collection[id].DisplayCoverURL)
	_, err = f.tracks.ConfirmCoverUpload(f.ctx, id, collectionCover.FileID)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.InvalidInput.Code, failure.Code)
	own, err := f.tracks.StartCoverUpload(f.ctx, id, "cover.webp")
	require.NoError(t, err)
	f.put(own, testkit.CoverWebPBytes(t))
	_, err = f.tracks.ConfirmCoverUpload(f.ctx, id, own.FileID)
	require.NoError(t, err)
	view, err := f.tracks.GetByIDView(f.ctx, id)
	require.NoError(t, err)
	require.NotNil(t, view.CoverURL)
	require.Equal(t, view.CoverURL, view.DisplayCoverURL)
	require.NotEqual(t, fallback.DisplayCoverURL, view.DisplayCoverURL)
	require.NoError(t, f.tracks.RemoveCover(f.ctx, id))
	view, err = f.tracks.GetByIDView(f.ctx, id)
	require.NoError(t, err)
	require.Equal(t, fallback.DisplayCoverURL, view.DisplayCoverURL)
	require.NoError(t, f.tracks.Delete(f.ctx, id))
	require.Equal(t, "ready", f.state(`SELECT state FROM files WHERE id=?`, collectionCover.FileID))
}

func TestRejectedCoverCommitsWhenViewUnavailable(t *testing.T) {
	f := newWorkflow(t)
	id := f.create()
	upload, err := f.tracks.StartCoverUpload(f.ctx, id, "cover.webp")
	require.NoError(t, err)
	f.put(upload, []byte("invalid"))
	f.exec(`ALTER TABLE collection_tracks RENAME TO unavailable_collection_tracks`)
	_, err = f.tracks.ConfirmCoverUploadView(f.ctx, id, upload.FileID)
	require.Error(t, err)
	require.Equal(t, "rejected", f.state(`SELECT state FROM files WHERE id=?`, upload.FileID))
	require.Equal(t, "", f.state(`SELECT COALESCE(cover_file_id,'') FROM tracks WHERE id=?`, id))
}

func TestDeletingTrackRetiresOnlyItsCover(t *testing.T) {
	f := newWorkflow(t)
	id := f.create()
	upload, err := f.tracks.StartCoverUpload(f.ctx, id, "cover.webp")
	require.NoError(t, err)
	f.put(upload, testkit.CoverWebPBytes(t))
	_, err = f.tracks.ConfirmCoverUpload(f.ctx, id, upload.FileID)
	require.NoError(t, err)
	require.NoError(t, f.tracks.Delete(f.ctx, id))
	require.Equal(t, "deleted", f.state(`SELECT state FROM files WHERE id=?`, upload.FileID))
	w := httptest.NewRecorder()
	f.store.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/"+upload.FileID, nil))
	require.Equal(t, http.StatusNotFound, w.Code)
}
