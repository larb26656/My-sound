package http_test

import (
	"net/http"
	"testing"

	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	trackhttp "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/http"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestNoteLifecycle(t *testing.T) {
	db := testkit.NewDatabase(t)
	router := httpx.NewRouter()
	svc := service.New(tracksqlite.NewRepository(db), librarysqlite.NewTrackViews(db), nil, db)
	trackhttp.NewHandler(svc).RegisterRoutes(router.Group("/api/v1/tracks"))
	track := createTrack(t, router)
	path := "/api/v1/tracks/" + track.ID + "/note"
	got := testkit.DecodeSuccess[service.Note](t, testkit.Request(t, router, http.MethodGet, path, nil, http.StatusOK))
	require.Empty(t, got.Content)
	for _, content := range []string{"# First", "Second [link](https://example.com)", ""} {
		got = testkit.DecodeSuccess[service.Note](t, testkit.Request(t, router, http.MethodPut, path, map[string]string{"content": content}, http.StatusOK))
		require.Equal(t, content, got.Content)
		got = testkit.DecodeSuccess[service.Note](t, testkit.Request(t, router, http.MethodGet, path, nil, http.StatusOK))
		require.Equal(t, content, got.Content)
	}
	testkit.Request(t, router, http.MethodPut, path, map[string]string{}, http.StatusBadRequest)
	testkit.Request(t, router, http.MethodGet, "/api/v1/tracks/missing/note", nil, http.StatusNotFound)
	testkit.Request(t, router, http.MethodPut, "/api/v1/tracks/missing/note", map[string]string{"content": "hi"}, http.StatusNotFound)
}
