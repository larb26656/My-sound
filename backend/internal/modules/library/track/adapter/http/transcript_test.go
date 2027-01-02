package http_test

import (
	"net/http"
	"sync"
	"testing"

	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	trackhttp "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/http"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestTranscriptLifecycle(t *testing.T) {
	db := testkit.NewDatabase(t)
	router := httpx.NewRouter()
	svc := service.New(tracksqlite.NewRepository(db), librarysqlite.NewTrackViews(db), nil, db)
	trackhttp.NewHandler(svc).RegisterRoutes(router.Group("/api/v1/tracks"))
	track := createTrack(t, router)
	path := "/api/v1/tracks/" + track.ID + "/transcript"
	payload := map[string]any{"revision": 0, "segments": []any{map[string]any{"id": "a", "text": "Hello", "startMs": 1000, "endMs": 2000}, map[string]any{"id": "b", "text": "Untimed"}, map[string]any{"id": "c", "text": "Again", "startMs": 3000}}}
	testkit.Request(t, router, http.MethodPut, path, payload, http.StatusConflict)
	for _, id := range []string{"one", "two"} {
		_, err := db.Exec(`INSERT INTO files (id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES (?, 'private', ?, ?, '[]', 100, 1, 2)`, id, id, id)
		require.NoError(t, err)
	}
	_, err := db.Exec(`UPDATE tracks SET state='ready', audio_file_id='one' WHERE id=?`, track.ID)
	require.NoError(t, err)
	saved := testkit.DecodeSuccess[model.Transcript](t, testkit.Request(t, router, http.MethodPut, path, payload, http.StatusCreated))
	require.Equal(t, 1, saved.Revision)
	require.True(t, saved.AudioBindingCurrent)
	require.Len(t, saved.Segments, 3)
	retry := testkit.DecodeSuccess[model.Transcript](t, testkit.Request(t, router, http.MethodPut, path, payload, http.StatusOK))
	require.Equal(t, 1, retry.Revision)
	payload["segments"] = []any{map[string]any{"id": "x", "text": "Changed"}}
	testkit.Request(t, router, http.MethodPut, path, payload, http.StatusConflict)
	payload["revision"] = 1
	testkit.Request(t, router, http.MethodPut, path, payload, http.StatusOK)
	_, err = db.Exec(`UPDATE tracks SET audio_file_id='two' WHERE id=?`, track.ID)
	require.NoError(t, err)
	stale := testkit.DecodeSuccess[model.Transcript](t, testkit.Request(t, router, http.MethodGet, path, nil, http.StatusOK))
	require.False(t, stale.AudioBindingCurrent)
	payload["revision"] = 2
	testkit.Request(t, router, http.MethodPut, path, payload, http.StatusConflict)
	payload["rebindToCurrentAudio"] = true
	rebound := testkit.DecodeSuccess[model.Transcript](t, testkit.Request(t, router, http.MethodPut, path, payload, http.StatusOK))
	require.Equal(t, 3, rebound.Revision)
	require.True(t, rebound.AudioBindingCurrent)
	testkit.Request(t, router, http.MethodDelete, "/api/v1/tracks/"+track.ID, nil, http.StatusNoContent)
	var count int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM track_transcripts`).Scan(&count))
	require.Zero(t, count)
}

func TestTranscriptConcurrentWrites(t *testing.T) {
	db := testkit.NewDatabase(t)
	svc := service.New(tracksqlite.NewRepository(db), librarysqlite.NewTrackViews(db), nil, db)
	ctx := t.Context()
	track, err := svc.Create(ctx, service.CreateTrackInput{Title: "Title", Artist: "Artist"})
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO files (id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES ('f','private','f','f','[]',100,1,2)`)
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE tracks SET state='ready', audio_file_id='f' WHERE id=?`, track.ID)
	require.NoError(t, err)
	_, _, err = svc.PutTranscript(ctx, track.ID, service.TranscriptInput{Segments: []model.TranscriptSegment{}})
	require.NoError(t, err)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, text := range []string{"one", "two"} {
		wg.Add(1)
		go func(text string) {
			defer wg.Done()
			_, _, err := svc.PutTranscript(ctx, track.ID, service.TranscriptInput{Revision: 1, Segments: []model.TranscriptSegment{{ID: "a", Text: text}}})
			results <- err
		}(text)
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	require.Equal(t, 1, successes)
}
