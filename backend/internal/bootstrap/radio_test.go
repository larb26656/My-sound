package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const radioStationsPath = "/api/v1/radio-stations"

type radioStationData struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StreamURL string    `json:"stream_url"`
	CreatedAt time.Time `json:"created_at"`
}

func withBearer(app *bootstrap.App, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		app.Router.ServeHTTP(w, r)
	})
}

func newRadioApp(t *testing.T) (*bootstrap.App, http.Handler) {
	t.Helper()
	app := newTestApp(t, "test-secret")
	t.Cleanup(app.Close)
	return app, withBearer(app, "test-secret")
}

func newRadioClient(t *testing.T) http.Handler {
	t.Helper()
	_, client := newRadioApp(t)
	return client
}

func radioStationIDs(stations []radioStationData) []string {
	ids := make([]string, 0, len(stations))
	for _, station := range stations {
		ids = append(ids, station.ID)
	}
	return ids
}

// pinRadioStation fixes the generated ID and creation time so ordering is deterministic.
func pinRadioStation(t *testing.T, app *bootstrap.App, client http.Handler, id string, createdAt time.Time) {
	t.Helper()
	created := createRadioStation(t, client, id, "https://radio.example.com/"+id)
	_, err := app.Pool.Exec(`UPDATE radio_stations SET id = ?, created_at = ? WHERE id = ?`, id, createdAt.UnixNano(), created.ID)
	require.NoError(t, err)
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

type radioStationPage struct {
	Data []radioStationData `json:"data"`
	Meta struct {
		NextCursor string `json:"nextCursor"`
		PageSize   int    `json:"pageSize"`
	} `json:"meta"`
}

// invalidRadioStationInputs lists bodies that both creation and editing reject.
var invalidRadioStationInputs = []struct {
	name string
	body any
}{
	{"malformed JSON", "{"},
	{"missing name", map[string]string{"stream_url": "https://radio.example.com/live"}},
	{"blank name", radioStationBody("  \t ", "https://radio.example.com/live")},
	{"missing stream URL", map[string]string{"name": "Jazz FM"}},
	{"blank stream URL", radioStationBody("Jazz FM", "   ")},
	{"relative URL", radioStationBody("Jazz FM", "/live")},
	{"URL without scheme", radioStationBody("Jazz FM", "radio.example.com/live")},
	{"scheme-relative URL", radioStationBody("Jazz FM", "//radio.example.com/live")},
	{"non-HTTP scheme", radioStationBody("Jazz FM", "ftp://radio.example.com/live")},
	{"opaque URL", radioStationBody("Jazz FM", "http:live")},
	{"URL without host", radioStationBody("Jazz FM", "http:///live")},
	{"URL with only a port", radioStationBody("Jazz FM", "http://:8000/live")},
	{"invalid port", radioStationBody("Jazz FM", "http://radio.example.com:abc/live")},
	{"port out of range", radioStationBody("Jazz FM", "http://radio.example.com:70000/live")},
	{"whitespace inside URL", radioStationBody("Jazz FM", "http://radio.example.com/my live")},
	{"invalid character in host", radioStationBody("Jazz FM", "http://exa<mple.com/live")},
	{"IPv4 octet out of range", radioStationBody("Jazz FM", "http://999.999.999.999/live")},
	{"too many IPv4 parts", radioStationBody("Jazz FM", "http://1.2.3.4.5/live")},
	{"numeric top-level label", radioStationBody("Jazz FM", "http://radio.123/live")},
	{"empty host label", radioStationBody("Jazz FM", "http://radio..example.com/live")},
	{"bracketed IPv4 address", radioStationBody("Jazz FM", "http://[192.168.1.20]/live")},
	{"IPv6 zone identifier", radioStationBody("Jazz FM", "http://[fe80::1%25en0]/live")},
	{"invalid internationalized host", radioStationBody("Jazz FM", "http://\u0301radio.example/live")},
	{"text before IPv6 address", radioStationBody("Jazz FM", "http://radio[::1]/live")},
	{"malformed escape", radioStationBody("Jazz FM", "http://radio.example.com/%zz")},
}

func TestCreateRadioStation(t *testing.T) {
	t.Run("should save the station and return its details", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Assert
		require.NotEmpty(t, created.ID)
		require.Equal(t, "Jazz FM", created.Name)
		require.Equal(t, "https://radio.example.com/live", created.StreamURL)
		require.False(t, created.CreatedAt.IsZero())
		require.Equal(t, []radioStationData{created}, listRadioStations(t, client))
	})

	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)

		// Act
		testkit.Request(t, app.Router, http.MethodPost, radioStationsPath, radioStationBody("Jazz FM", "https://radio.example.com/live"), http.StatusUnauthorized)

		// Assert
		require.Empty(t, listRadioStations(t, client))
	})

	t.Run("should reject invalid input", func(t *testing.T) {
		client := newRadioClient(t)
		for _, tc := range invalidRadioStationInputs {
			t.Run(tc.name, func(t *testing.T) {
				// Act
				failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPost, radioStationsPath, tc.body, http.StatusBadRequest))

				// Assert
				require.Equal(t, "VALIDATION", failure.Code)
				require.Empty(t, listRadioStations(t, client))
			})
		}
	})

	t.Run("should accept absolute HTTP and HTTPS stream URLs", func(t *testing.T) {
		client := newRadioClient(t)
		for _, streamURL := range []string{
			"http://radio.example.com/live",
			"https://radio.example.com:8443/stream.mp3?token=a%2Fb&x=1",
			"http://192.168.1.20:8000/;",
			"http://[::1]:8000/live",
			"HTTPS://Radio.Example.com",
			"http://localhost:8000/live",
			"http://nas/live",
			"http://my_nas.local/live",
			"http://radio-1.home.arpa./live",
			"http://[2001:db8::1]/live",
			"http://listener:secret@[::1]:8000?ids[]=1",
			"https://bücher.example/live",
			"https://xn--bcher-kva.example/live",
			"https://วิทยุ.example/live",
		} {
			t.Run(streamURL, func(t *testing.T) {
				// Act
				created := createRadioStation(t, client, "Jazz FM", streamURL)

				// Assert
				require.Equal(t, streamURL, created.StreamURL)
			})
		}
	})

	t.Run("should trim surrounding whitespace", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		created := createRadioStation(t, client, "  Jazz FM ", " https://radio.example.com/live\n")

		// Assert
		require.Equal(t, "Jazz FM", created.Name)
		require.Equal(t, "https://radio.example.com/live", created.StreamURL)
	})

	t.Run("should allow duplicate names and stream URLs", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)
		first := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		second := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Assert
		require.NotEqual(t, first.ID, second.ID)
		require.ElementsMatch(t, []radioStationData{first, second}, listRadioStations(t, client))
	})

	t.Run("should save without contacting the stream", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)
		var contacts atomic.Int32
		stream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			contacts.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer stream.Close()

		// Act
		created := createRadioStation(t, client, "Offline FM", stream.URL+"/live")

		// Assert
		require.Equal(t, stream.URL+"/live", created.StreamURL)
		require.Zero(t, contacts.Load())
	})
}

func TestListRadioStations(t *testing.T) {
	t.Run("should return an empty list when no stations exist", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		stations := listRadioStations(t, client)

		// Assert
		require.NotNil(t, stations)
		require.Empty(t, stations)
	})

	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, _ := newRadioApp(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, app.Router, http.MethodGet, radioStationsPath, nil, http.StatusUnauthorized))

		// Assert
		require.Equal(t, "UNAUTHORIZED", failure.Code)
	})

	t.Run("should return the newest stations first", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		pinRadioStation(t, app, client, "a", base)
		pinRadioStation(t, app, client, "b", base.Add(2*time.Hour))
		pinRadioStation(t, app, client, "c", base.Add(time.Hour))

		// Act
		stations := listRadioStations(t, client)

		// Assert
		require.Equal(t, []string{"b", "c", "a"}, radioStationIDs(stations))
	})

	t.Run("should order by ID when creation times are equal", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		for _, id := range []string{"c", "a", "b"} {
			pinRadioStation(t, app, client, id, base)
		}

		// Act
		stations := listRadioStations(t, client)

		// Assert
		require.Equal(t, []string{"a", "b", "c"}, radioStationIDs(stations))
	})

	t.Run("should return the next page when a cursor is supplied", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)
		first := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/jazz")
		second := createRadioStation(t, client, "Ambient FM", "https://radio.example.com/ambient")

		// Act
		one := testkit.Decode[radioStationPage](t, testkit.Request(t, client, http.MethodGet, radioStationsPath+"?pageSize=1", nil, http.StatusOK))
		two := testkit.Decode[radioStationPage](t, testkit.Request(t, client, http.MethodGet, radioStationsPath+"?pageSize=1&cursor="+one.Meta.NextCursor, nil, http.StatusOK))

		// Assert
		require.Len(t, one.Data, 1)
		require.NotEmpty(t, one.Meta.NextCursor)
		require.Equal(t, 1, one.Meta.PageSize)
		require.Len(t, two.Data, 1)
		require.ElementsMatch(t, []string{first.ID, second.ID}, []string{one.Data[0].ID, two.Data[0].ID})
		require.Empty(t, two.Meta.NextCursor)
	})

	t.Run("should continue after stations that share a creation time", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		for _, id := range []string{
			"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
			"cccccccc-cccc-cccc-cccc-cccccccccccc",
		} {
			pinRadioStation(t, app, client, id, base)
		}

		// Act
		one := testkit.Decode[radioStationPage](t, testkit.Request(t, client, http.MethodGet, radioStationsPath+"?pageSize=1", nil, http.StatusOK))
		rest := testkit.Decode[radioStationPage](t, testkit.Request(t, client, http.MethodGet, radioStationsPath+"?pageSize=2&cursor="+one.Meta.NextCursor, nil, http.StatusOK))

		// Assert
		require.Equal(t, []string{"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"}, radioStationIDs(one.Data))
		require.Equal(t, []string{"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", "cccccccc-cccc-cccc-cccc-cccccccccccc"}, radioStationIDs(rest.Data))
		require.Empty(t, rest.Meta.NextCursor)
	})

	t.Run("should reject an invalid cursor", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodGet, radioStationsPath+"?cursor=invalid", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})

	t.Run("should reject an invalid page size", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodGet, radioStationsPath+"?pageSize=0", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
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

func radioStationPath(id string) string { return radioStationsPath + "/" + id }

func TestEditRadioStation(t *testing.T) {
	t.Run("should save the new details and keep the ID and creation time", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		edited := testkit.DecodeSuccess[radioStationData](t, testkit.Request(t, client, http.MethodPut, radioStationPath(created.ID), radioStationBody(" Late Jazz ", " http://radio.example.com:8000/new "), http.StatusOK))

		// Assert
		want := radioStationData{ID: created.ID, Name: "Late Jazz", StreamURL: "http://radio.example.com:8000/new", CreatedAt: created.CreatedAt}
		require.Equal(t, want, edited)
		require.Equal(t, []radioStationData{want}, listRadioStations(t, client))
	})

	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, app.Router, http.MethodPut, radioStationPath(created.ID), radioStationBody("Late Jazz", "https://radio.example.com/new"), http.StatusUnauthorized)

		// Assert
		require.Equal(t, []radioStationData{created}, listRadioStations(t, client))
	})

	t.Run("should reject invalid input and keep the saved station", func(t *testing.T) {
		client := newRadioClient(t)
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")
		for _, tc := range invalidRadioStationInputs {
			t.Run(tc.name, func(t *testing.T) {
				// Act
				failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPut, radioStationPath(created.ID), tc.body, http.StatusBadRequest))

				// Assert
				require.Equal(t, "VALIDATION", failure.Code)
				require.Equal(t, []radioStationData{created}, listRadioStations(t, client))
			})
		}
	})

	t.Run("should allow the name and stream URL of another station", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)
		first := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")
		second := createRadioStation(t, client, "Ambient FM", "https://radio.example.com/ambient")

		// Act
		edited := testkit.DecodeSuccess[radioStationData](t, testkit.Request(t, client, http.MethodPut, radioStationPath(second.ID), radioStationBody(first.Name, first.StreamURL), http.StatusOK))

		// Assert
		want := radioStationData{ID: second.ID, Name: first.Name, StreamURL: first.StreamURL, CreatedAt: second.CreatedAt}
		require.Equal(t, want, edited)
		require.ElementsMatch(t, []radioStationData{first, want}, listRadioStations(t, client))
	})

	t.Run("should return not found when the station does not exist", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPut, radioStationPath("missing"), radioStationBody("Jazz FM", "https://radio.example.com/live"), http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
		require.Empty(t, listRadioStations(t, client))
	})
}

func TestDeleteRadioStation(t *testing.T) {
	t.Run("should remove only the given station", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)
		removed := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")
		kept := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, client, http.MethodDelete, radioStationPath(removed.ID), nil, http.StatusNoContent)

		// Assert
		require.Equal(t, []radioStationData{kept}, listRadioStations(t, client))
	})

	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newRadioApp(t)
		created := createRadioStation(t, client, "Jazz FM", "https://radio.example.com/live")

		// Act
		testkit.Request(t, app.Router, http.MethodDelete, radioStationPath(created.ID), nil, http.StatusUnauthorized)

		// Assert
		require.Equal(t, []radioStationData{created}, listRadioStations(t, client))
	})

	t.Run("should return not found when the station does not exist", func(t *testing.T) {
		// Arrange
		client := newRadioClient(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodDelete, radioStationPath("missing"), nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})
}
