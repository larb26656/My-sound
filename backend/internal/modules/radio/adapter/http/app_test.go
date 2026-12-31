package http_test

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

const appRadioStationsPath = "/api/v1/radio-stations"

type appRadioStationData struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StreamURL string    `json:"stream_url"`
	CreatedAt time.Time `json:"created_at"`
}

func appNewRadioApp(t *testing.T) (*apptest.App, http.Handler) {
	t.Helper()
	app := apptest.NewApp(t)
	return app, apptest.WithBearer(app, app.Config.APIKey)
}

func appRadioStationBody(name, streamURL string) map[string]string {
	return map[string]string{"name": name, "stream_url": streamURL}
}

func appCreateRadioStation(t *testing.T, client http.Handler, name, streamURL string) appRadioStationData {
	t.Helper()
	return testkit.DecodeSuccess[appRadioStationData](t, testkit.Request(t, client, http.MethodPost, appRadioStationsPath, appRadioStationBody(name, streamURL), http.StatusCreated))
}

func appListRadioStations(t *testing.T, client http.Handler) []appRadioStationData {
	t.Helper()
	return testkit.DecodeSuccess[[]appRadioStationData](t, testkit.Request(t, client, http.MethodGet, appRadioStationsPath, nil, http.StatusOK))
}

func appRadioStationPath(id string) string { return appRadioStationsPath + "/" + id }

func TestCreateRadioStationRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)

		// Act
		testkit.Request(t, app.Router, http.MethodPost, appRadioStationsPath, appRadioStationBody("Jazz FM", "https://radio.example.com/live"), http.StatusUnauthorized)

		// Assert
		require.Empty(t, appListRadioStations(t, client))
	})
}

func TestListRadioStationsAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, _ := appNewRadioApp(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, app.Router, http.MethodGet, appRadioStationsPath, nil, http.StatusUnauthorized))

		// Assert
		require.Equal(t, "UNAUTHORIZED", failure.Code)
	})

	t.Run("should share the list across authenticated credentials", func(t *testing.T) {
		// Arrange
		app, apiKeyClient := appNewRadioApp(t)
		login := testkit.DecodeSuccess[struct {
			AccessToken string `json:"access_token"`
		}](t, testkit.Request(t, app.Router, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "secret"}, http.StatusOK))
		created := appCreateRadioStation(t, apptest.WithBearer(app, login.AccessToken), "Jazz FM", "https://radio.example.com/live")

		// Act
		stations := appListRadioStations(t, apiKeyClient)

		// Assert
		require.Equal(t, []appRadioStationData{created}, stations)
	})
}

func TestEditRadioStationRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		created := appCreateRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, app.Router, http.MethodPut, appRadioStationPath(created.ID), appRadioStationBody("Late Jazz", "https://radio.example.com/new"), http.StatusUnauthorized)

		// Assert
		require.Equal(t, []appRadioStationData{created}, appListRadioStations(t, client))
	})
}

func TestDeleteRadioStationRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		created := appCreateRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, app.Router, http.MethodDelete, appRadioStationPath(created.ID), nil, http.StatusUnauthorized)

		// Assert
		require.Equal(t, []appRadioStationData{created}, appListRadioStations(t, client))
	})
}

func appUploadRadioCover(t *testing.T, app *apptest.App, client http.Handler, base string, content []byte) string {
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

func appRadioCover(t *testing.T, client http.Handler, stationID string) *string {
	t.Helper()
	rows := testkit.DecodeSuccess[[]struct {
		ID       string  `json:"id"`
		CoverURL *string `json:"cover_url"`
	}](t, testkit.Request(t, client, http.MethodGet, appRadioStationsPath, nil, http.StatusOK))
	for _, row := range rows {
		if row.ID == stationID {
			return row.CoverURL
		}
	}
	t.Fatal("station missing")
	return nil
}

func appRadioMedia(app *apptest.App, url string) int {
	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
	return w.Code
}

func TestRadioCoverLifecycle(t *testing.T) {
	t.Run("should start with no cover", func(t *testing.T) {
		// Arrange
		_, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")

		// Act
		cover := appRadioCover(t, client, station.ID)

		// Assert
		require.Nil(t, cover)
	})

	t.Run("should reject a file issued for another station", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")
		other := appCreateRadioStation(t, client, "Other", "https://example.com/other")
		first := appUploadRadioCover(t, app, client, appRadioStationPath(station.ID), testkit.CoverWebPBytes(t))

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPost, appRadioStationPath(other.ID)+"/cover/uploads/"+first+"/confirm", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Nil(t, appRadioCover(t, client, other.ID))
	})

	t.Run("should serve a confirmed cover and keep it after an edit", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")
		base := appRadioStationPath(station.ID)
		first := appUploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
		firstURL := appRadioCover(t, client, station.ID)
		testkit.Request(t, client, http.MethodPut, base, appRadioStationBody("Edited", "https://example.com/live"), http.StatusOK)

		// Assert
		require.NotNil(t, firstURL)
		require.Equal(t, http.StatusOK, appRadioMedia(app, *firstURL))
		require.Equal(t, firstURL, appRadioCover(t, client, station.ID))
	})

	t.Run("should keep the current cover when a replacement image is invalid", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")
		base := appRadioStationPath(station.ID)
		first := appUploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
		firstURL := appRadioCover(t, client, station.ID)
		invalid := appUploadRadioCover(t, app, client, base, []byte("invalid"))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+invalid+"/confirm", nil, http.StatusBadRequest)

		// Assert
		require.Equal(t, firstURL, appRadioCover(t, client, station.ID))
	})

	t.Run("should retire the previous cover after a successful replacement", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")
		base := appRadioStationPath(station.ID)
		first := appUploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusNoContent)
		firstURL := appRadioCover(t, client, station.ID)
		second := appUploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil, http.StatusNoContent)

		// Assert
		require.NotEqual(t, *firstURL, *appRadioCover(t, client, station.ID))
		require.Equal(t, http.StatusNotFound, appRadioMedia(app, *firstURL))
	})

	t.Run("should stop serving the cover after it is removed", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")
		base := appRadioStationPath(station.ID)
		fileID := appUploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusNoContent)
		coverURL := appRadioCover(t, client, station.ID)

		// Act
		testkit.Request(t, client, http.MethodDelete, base+"/cover", nil, http.StatusNoContent)

		// Assert
		require.Nil(t, appRadioCover(t, client, station.ID))
		require.Equal(t, http.StatusNotFound, appRadioMedia(app, *coverURL))
	})

	t.Run("should stop serving the cover after the station is deleted", func(t *testing.T) {
		// Arrange
		app, client := appNewRadioApp(t)
		station := appCreateRadioStation(t, client, "Jazz", "https://example.com/live")
		base := appRadioStationPath(station.ID)
		fileID := appUploadRadioCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusNoContent)
		coverURL := appRadioCover(t, client, station.ID)

		// Act
		testkit.Request(t, client, http.MethodDelete, base, nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, appRadioMedia(app, *coverURL))
	})
}
