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
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	svc "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type workflow struct {
	t           *testing.T
	ctx         context.Context
	db          *database.Pool
	store       *filelocal.Store
	collections *svc.Service
}

func newWorkflow(t *testing.T) workflow {
	t.Helper()
	db := testkit.NewDatabase(t)
	filesRepo := filesqlite.NewRepository(db)
	buckets := map[string]bool{"public": true, "private": false}
	store, err := filelocal.NewWithLookups(t.TempDir(), filelocal.LookupFromRepository(filesRepo, buckets), filelocal.LocationLookupFromRepository(filesRepo, buckets), "")
	require.NoError(t, err)
	files, err := filesvc.New(filesRepo, store, filesvc.Config{Buckets: buckets, Validators: map[string]filesvc.Validator{"cover-webp": filesvc.ValidateCover}})
	require.NoError(t, err)
	tracks := tracksvc.New(tracksqlite.NewRepository(db), librarysqlite.NewTrackViews(db), files, db)
	return workflow{t, context.Background(), db, store, svc.New(collectionsqlite.NewRepository(db), tracks, files, db)}
}

func (f workflow) exec(q string, args ...any) {
	f.t.Helper()
	_, err := f.db.ExecContext(f.ctx, q, args...)
	require.NoError(f.t, err)
}

func (f workflow) collection(name string) string {
	f.t.Helper()
	c, err := f.collections.Create(f.ctx, svc.CreateCollectionInput{Name: name, Type: model.Album})
	require.NoError(f.t, err)
	return c.ID
}

func (f workflow) track(id string) {
	f.t.Helper()
	f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'private',?,?,'[]',100,1,1)`, id, id, id)
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, id, id, id)
}

func (f workflow) add(c, id, from string) {
	f.t.Helper()
	_, err := f.collections.AddTrack(f.ctx, svc.AddTrackInput{CollectionID: c, TrackID: id, MoveFromCollectionID: from})
	require.NoError(f.t, err)
}

func (f workflow) value(q string, args ...any) string {
	f.t.Helper()
	var result string
	require.NoError(f.t, f.db.QueryRowContext(f.ctx, q, args...).Scan(&result))
	return result
}

func (f workflow) upload(id string) fileapi.Upload {
	return f.uploadBytes(id, testkit.CoverWebPBytes(f.t))
}

func (f workflow) uploadBytes(id string, data []byte) fileapi.Upload {
	f.t.Helper()
	u, err := f.collections.StartCoverUpload(f.ctx, id, "cover.webp")
	require.NoError(f.t, err)
	target, err := url.Parse(u.PutURL)
	require.NoError(f.t, err)
	w := httptest.NewRecorder()
	f.store.ServeHTTP(w, httptest.NewRequest(http.MethodPut, target.RequestURI(), bytes.NewReader(data)))
	require.Equal(f.t, http.StatusCreated, w.Code, w.Body.String())
	return u
}

func TestMembershipMoveRollbackAndDeletion(t *testing.T) {
	f := newWorkflow(t)
	from, to := f.collection("From"), f.collection("To")
	f.track("t1")
	f.track("t2")
	f.add(from, "t1", "")
	f.add(to, "t2", "")
	_, err := f.collections.AddTrack(f.ctx, svc.AddTrackInput{CollectionID: to, TrackID: "t1"})
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, svc.ErrTrackInAnotherCollection.Code, appErr.Code)
	f.exec(`CREATE TRIGGER fail_move BEFORE INSERT ON collection_tracks WHEN NEW.track_id = 't1' BEGIN SELECT RAISE(ABORT,'failure'); END`)
	_, err = f.collections.AddTrack(f.ctx, svc.AddTrackInput{CollectionID: to, TrackID: "t1", MoveFromCollectionID: from})
	require.Error(t, err)
	require.Equal(t, from, f.value(`SELECT collection_id FROM collection_tracks WHERE track_id='t1'`))
	f.exec(`DROP TRIGGER fail_move`)
	f.exec(`UPDATE collection_tracks SET added_at=1 WHERE track_id='t1'`)
	f.add(to, "t1", from)
	require.NotEqual(t, "1", f.value(`SELECT added_at FROM collection_tracks WHERE track_id='t1'`))
	detail, err := f.collections.GetDetail(f.ctx, to, svc.TrackSort{})
	require.NoError(t, err)
	require.Equal(t, "t2", detail.Tracks[0].Track.ID)
	require.Equal(t, "t1", detail.Tracks[1].Track.ID)
	_, err = f.collections.ReorderTracks(f.ctx, svc.ReorderTracksInput{CollectionID: to, TrackIDs: []string{"t1", "t1"}})
	require.Error(t, err)
	f.exec(`CREATE TRIGGER fail_reorder BEFORE UPDATE ON collection_tracks WHEN NEW.track_id='t2' BEGIN SELECT RAISE(ABORT,'failure'); END`)
	_, err = f.collections.ReorderTracks(f.ctx, svc.ReorderTracksInput{CollectionID: to, TrackIDs: []string{"t1", "t2"}})
	require.Error(t, err)
	require.Equal(t, "1", f.value(`SELECT position FROM collection_tracks WHERE track_id='t1'`))
	f.exec(`DROP TRIGGER fail_reorder`)
	detail, err = f.collections.ReorderTracks(f.ctx, svc.ReorderTracksInput{CollectionID: to, TrackIDs: []string{"t1", "t2"}})
	require.NoError(t, err)
	require.Equal(t, "t1", detail.Tracks[0].Track.ID)
	require.NoError(t, f.collections.Delete(f.ctx, to))
	require.Equal(t, "2", f.value(`SELECT count(*) FROM tracks`))
	require.Equal(t, "0", f.value(`SELECT count(*) FROM collection_tracks`))
}

func TestCoverOwnershipReplacementAndRollback(t *testing.T) {
	f := newWorkflow(t)
	owner, other := f.collection("Owner"), f.collection("Other")
	f.track("owned-track")
	f.add(owner, "owned-track", "")
	first := f.upload(owner)
	foreign := f.upload(other)
	_, err := f.collections.ConfirmCoverUpload(f.ctx, owner, foreign.FileID)
	require.Error(t, err)
	require.Equal(t, "pending", f.value(`SELECT state FROM files WHERE id=?`, foreign.FileID))
	_, err = f.collections.ConfirmCoverUpload(f.ctx, owner, first.FileID)
	require.NoError(t, err)
	_, err = f.collections.ConfirmCoverUpload(f.ctx, owner, first.FileID)
	require.NoError(t, err)
	second := f.upload(owner)
	f.exec(`CREATE TRIGGER fail_cover BEFORE UPDATE ON files WHEN NEW.state='deleted' BEGIN SELECT RAISE(ABORT,'failure'); END`)
	_, err = f.collections.ConfirmCoverUpload(f.ctx, owner, second.FileID)
	require.Error(t, err)
	require.Equal(t, first.FileID, f.value(`SELECT cover_file_id FROM collections WHERE id=?`, owner))
	require.Equal(t, "pending", f.value(`SELECT state FROM files WHERE id=?`, second.FileID))
	require.Error(t, f.collections.Delete(f.ctx, owner))
	require.Equal(t, owner, f.value(`SELECT collection_id FROM collection_tracks WHERE track_id='owned-track'`))
	require.Equal(t, first.FileID, f.value(`SELECT cover_file_id FROM collections WHERE id=?`, owner))
	f.exec(`DROP TRIGGER fail_cover`)
	_, err = f.collections.ConfirmCoverUpload(f.ctx, owner, second.FileID)
	require.NoError(t, err)
	require.Equal(t, "deleted", f.value(`SELECT state FROM files WHERE id=?`, first.FileID))
	require.NoError(t, f.collections.RemoveCover(f.ctx, owner))
	require.Equal(t, "deleted", f.value(`SELECT state FROM files WHERE id=?`, second.FileID))
}

func TestRejectedCoverCommitsRejectionWithoutReplacingCover(t *testing.T) {
	f := newWorkflow(t)
	id := f.collection("Album")
	first := f.upload(id)
	_, err := f.collections.ConfirmCoverUpload(f.ctx, id, first.FileID)
	require.NoError(t, err)
	invalid := f.uploadBytes(id, []byte("invalid webp"))
	_, err = f.collections.ConfirmCoverUpload(f.ctx, id, invalid.FileID)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.InvalidInput.Code, failure.Code)
	require.Equal(t, "rejected", f.value(`SELECT state FROM files WHERE id=?`, invalid.FileID))
	require.Equal(t, first.FileID, f.value(`SELECT cover_file_id FROM collections WHERE id=?`, id))
}
