package http_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestCoverReplacementRollsBackFileConfirmation(t *testing.T) {
	app := apptest.NewApp(t)
	api := apptest.WithBearer(app, app.Config.APIKey)
	created := testkit.DecodeSuccess[struct {
		ID string `json:"id"`
	}](t, testkit.Request(t, api, http.MethodPost, playlistsPath, map[string]string{"name": "Mix"}, http.StatusCreated))
	base := playlistPath(created.ID)
	start := func() string {
		t.Helper()
		upload := testkit.DecodeSuccess[struct {
			FileID    string `json:"file_id"`
			UploadURL string `json:"upload_url"`
		}](t, testkit.Request(t, api, http.MethodPost, base+"/cover/uploads", map[string]string{"filename": "cover.webp"}, http.StatusCreated))
		rec := httptest.NewRecorder()
		app.Router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, upload.UploadURL, bytes.NewReader(testkit.CoverWebPBytes(t))))
		require.Equal(t, http.StatusCreated, rec.Code)
		return upload.FileID
	}
	old := start()
	testkit.Request(t, api, http.MethodPost, base+"/cover/uploads/"+old+"/confirm", nil, http.StatusOK)
	replacement := start()
	_, err := app.Pool.Exec(`CREATE TRIGGER reject_playlist_cover_cleanup BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'cleanup failed'); END`)
	require.NoError(t, err)
	testkit.Request(t, api, http.MethodPost, base+"/cover/uploads/"+replacement+"/confirm", nil, http.StatusInternalServerError)
	var coverID, state string
	require.NoError(t, app.Pool.QueryRow(`SELECT cover_file_id FROM playlists WHERE id=?`, created.ID).Scan(&coverID))
	require.Equal(t, old, coverID)
	require.NoError(t, app.Pool.QueryRow(`SELECT state FROM files WHERE id=?`, replacement).Scan(&state))
	require.Equal(t, "pending", state)
}
