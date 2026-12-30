package radio

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

const radioStationsPath = "/api/v1/radio-stations"

type radioStationData struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StreamURL string    `json:"stream_url"`
	CreatedAt time.Time `json:"created_at"`
}

func newRadioApp(t *testing.T) (*apptest.App, http.Handler) {
	t.Helper()
	app := apptest.NewApp(t)
	return app, apptest.WithBearer(app, app.Config.APIKey)
}

func radioStationBody(name, streamURL string) map[string]string {
	return map[string]string{"name": name, "stream_url": streamURL}
}

func createRadioStation(t *testing.T, client http.Handler, name, streamURL string) radioStationData {
	t.Helper()
	return testkit.DecodeSuccess[radioStationData](t, testkit.Request(t, client, http.MethodPost, radioStationsPath, radioStationBody(name, streamURL), http.StatusCreated))
}

func listRadioStations(t *testing.T, client http.Handler) []radioStationData {
	t.Helper()
	return testkit.DecodeSuccess[[]radioStationData](t, testkit.Request(t, client, http.MethodGet, radioStationsPath, nil, http.StatusOK))
}

func radioStationPath(id string) string { return radioStationsPath + "/" + id }

func TestCreateRadioStationRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)

		// Act
		testkit.Request(t, app.Router, http.MethodPost, radioStationsPath, radioStationBody("Jazz FM", "https://radio.example.com/live"), http.StatusUnauthorized)

		// Assert
		require.Empty(t, listRadioStations(t, client))
	})
}

func TestListRadioStationsAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, _ := newRadioApp(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, app.Router, http.MethodGet, radioStationsPath, nil, http.StatusUnauthorized))

		// Assert
		require.Equal(t, "UNAUTHORIZED", failure.Code)
	})

	t.Run("should share the list across authenticated credentials", func(t *testing.T) {
		// Arrange
		app, apiKeyClient := newRadioApp(t)
		login := testkit.DecodeSuccess[struct {
			AccessToken string `json:"access_token"`
		}](t, testkit.Request(t, app.Router, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "secret"}, http.StatusOK))
		created := createRadioStation(t, apptest.WithBearer(app, login.AccessToken), "Jazz FM", "https://radio.example.com/live")

		// Act
		stations := listRadioStations(t, apiKeyClient)

		// Assert
		require.Equal(t, []radioStationData{created}, stations)
	})
}

func TestEditRadioStationRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, app.Router, http.MethodPut, radioStationPath(created.ID), radioStationBody("Late Jazz", "https://radio.example.com/new"), http.StatusUnauthorized)

		// Assert
		require.Equal(t, []radioStationData{created}, listRadioStations(t, client))
	})
}

func TestDeleteRadioStationRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, app.Router, http.MethodDelete, radioStationPath(created.ID), nil, http.StatusUnauthorized)

		// Assert
		require.Equal(t, []radioStationData{created}, listRadioStations(t, client))
	})
}

func uploadRadioCover(t *testing.T, app *apptest.App, client http.Handler, base string, content []byte) string {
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

func radioCover(t *testing.T, client http.Handler, stationID string) *string {
	t.Helper()
	rows := testkit.DecodeSuccess[[]struct {
		ID       string  `json:"id"`
		CoverURL *string `json:"cover_url"`
	}](t, testkit.Request(t, client, http.MethodGet, radioStationsPath, nil, http.StatusOK))
	for _, row := range rows {
		if row.ID == stationID {
			return row.CoverURL
		}
	}
	t.Fatal("station missing")
	return nil
}

func radioMedia(app *apptest.App, url string) int {
	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
	return w.Code
}

func TestRadioCoverLifecycle(t *testing.T) {
	t.Run("should start with no cover", func(t *testing.T) {
		// Arrange
		_, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")

		// Act
		cover := radioCover(t, client, station.ID)

		// Assert
		require.Nil(t, cover)
	})

	t.Run("should reject a file issued for another station", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")
		other := createRadioStation(t, client, "Other", "https://example.com/other")
		first := uploadRadioCover(t, app, client, radioStationPath(station.ID), testkit.CoverWebPBytes(t))

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPost, radioStationPath(other.ID)+"/cover/uploads/"+first+"/confirm", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Nil(t, radioCover(t, client, other.ID))
	})

	t.Run("should serve a confirmed cover and keep it after an edit", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")
		base := radioStationPath(station.ID)
		first := uploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
		firstURL := radioCover(t, client, station.ID)
		testkit.Request(t, client, http.MethodPut, base, radioStationBody("Edited", "https://example.com/live"), http.StatusOK)

		// Assert
		require.NotNil(t, firstURL)
		require.Equal(t, http.StatusOK, radioMedia(app, *firstURL))
		require.Equal(t, firstURL, radioCover(t, client, station.ID))
	})

	t.Run("should keep the current cover when a replacement image is invalid", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")
		base := radioStationPath(station.ID)
		first := uploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
		firstURL := radioCover(t, client, station.ID)
		invalid := uploadRadioCover(t, app, client, base, []byte("invalid"))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+invalid+"/confirm", nil, http.StatusBadRequest)

		// Assert
		require.Equal(t, firstURL, radioCover(t, client, station.ID))
	})

	t.Run("should retire the previous cover after a successful replacement", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")
		base := radioStationPath(station.ID)
		first := uploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
		firstURL := radioCover(t, client, station.ID)
		second := uploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil, http.StatusNoContent)

		// Assert
		require.NotEqual(t, *firstURL, *radioCover(t, client, station.ID))
		require.Equal(t, http.StatusNotFound, radioMedia(app, *firstURL))
	})

	t.Run("should stop serving the cover after it is removed", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")
		base := radioStationPath(station.ID)
		fileID := uploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusNoContent)
		coverURL := radioCover(t, client, station.ID)

		// Act
		testkit.Request(t, client, http.MethodDelete, base+"/cover", nil, http.StatusNoContent)

		// Assert
		require.Nil(t, radioCover(t, client, station.ID))
		require.Equal(t, http.StatusNotFound, radioMedia(app, *coverURL))
	})

	t.Run("should stop serving the cover after the station is deleted", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		station := createRadioStation(t, client, "Jazz", "https://example.com/live")
		base := radioStationPath(station.ID)
		fileID := uploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusNoContent)
		coverURL := radioCover(t, client, station.ID)

		// Act
		testkit.Request(t, client, http.MethodDelete, base, nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, radioMedia(app, *coverURL))
	})
}
