package radio

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

const (
	radioStationsPath = "/api/v1/radio-stations"
	coverWebP         = "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="
)

type radioStationData struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StreamURL string    `json:"stream_url"`
	CreatedAt time.Time `json:"created_at"`
}

func withBearer(app *apptest.App, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		app.Router.ServeHTTP(w, r)
	})
}

func newRadioApp(t *testing.T) (*apptest.App, http.Handler) {
	t.Helper()
	app := apptest.NewApp(t)
	return app, withBearer(app, app.Config.APIKey)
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
		created := createRadioStation(t, withBearer(app, login.AccessToken), "Jazz FM", "https://radio.example.com/live")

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
