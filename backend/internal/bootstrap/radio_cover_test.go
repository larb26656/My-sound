package bootstrap_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestRadioCoverLifecycle(t *testing.T) {
	app, client := newRadioApp(t)
	station := createRadioStation(t, client, "Jazz", "https://example.com/live")
	other := createRadioStation(t, client, "Other", "https://example.com/other")
	base := radioStationsPath + "/" + station.ID
	image, err := base64.StdEncoding.DecodeString(coverWebP)
	require.NoError(t, err)
	upload := func(content []byte) string {
		t.Helper()
		u := testkit.DecodeSuccess[struct {
			FileID    string `json:"file_id"`
			UploadURL string `json:"upload_url"`
		}](t, testkit.Request(t, client, http.MethodPost, base+"/cover/uploads", map[string]string{"filename": "cover.webp"}, http.StatusCreated))
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.UploadURL, bytes.NewReader(content)))
		require.Equal(t, http.StatusCreated, w.Code)
		return u.FileID
	}
	cover := func() *string {
		t.Helper()
		rows := testkit.DecodeSuccess[[]struct {
			ID       string  `json:"id"`
			CoverURL *string `json:"cover_url"`
		}](t, testkit.Request(t, client, http.MethodGet, radioStationsPath, nil, http.StatusOK))
		for _, row := range rows {
			if row.ID == station.ID {
				return row.CoverURL
			}
		}
		t.Fatal("station missing")
		return nil
	}
	media := func(url string) int {
		t.Helper()
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		return w.Code
	}
	require.Nil(t, cover())
	first := upload(image)
	testkit.Request(t, client, http.MethodPost, radioStationsPath+"/"+other.ID+"/cover/uploads/"+first+"/confirm", nil, http.StatusBadRequest)
	testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
	firstURL := cover()
	require.NotNil(t, firstURL)
	require.Equal(t, http.StatusOK, media(*firstURL))
	testkit.Request(t, client, http.MethodPut, base, radioStationBody("Edited", "https://example.com/live"), http.StatusOK)
	require.Equal(t, firstURL, cover())
	invalid := upload([]byte("invalid"))
	testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+invalid+"/confirm", nil, http.StatusBadRequest)
	require.Equal(t, firstURL, cover())
	second := upload(image)
	testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil, http.StatusNoContent)
	require.NotEqual(t, *firstURL, *cover())
	require.Equal(t, http.StatusNotFound, media(*firstURL))
	secondURL := cover()
	testkit.Request(t, client, http.MethodDelete, base+"/cover", nil, http.StatusNoContent)
	require.Nil(t, cover())
	require.Equal(t, http.StatusNotFound, media(*secondURL))
	third := upload(image)
	testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+third+"/confirm", nil, http.StatusNoContent)
	thirdURL := cover()
	testkit.Request(t, client, http.MethodDelete, base, nil, http.StatusNoContent)
	require.Equal(t, http.StatusNotFound, media(*thirdURL))
}
