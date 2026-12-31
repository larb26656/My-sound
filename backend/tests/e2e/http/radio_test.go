package http_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestRadioStationLifecycle(t *testing.T) {
	app := apptest.NewApp(t)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	client := server.Client()
	request := func(method, path string, body any, token string, status int) []byte {
		t.Helper()
		var payload []byte
		var err error
		if body != nil {
			payload, err = json.Marshal(body)
			require.NoError(t, err)
		}
		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(payload))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, "%s", data)
		return data
	}
	const stations = "/api/v1/radio-stations"
	request(http.MethodGet, stations, nil, "", http.StatusUnauthorized)
	var created struct {
		Data struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			StreamURL string `json:"stream_url"`
		} `json:"data"`
	}
	data := request(http.MethodPost, stations, map[string]string{"name": " Jazz ", "stream_url": " https://example.com/live "}, app.Config.APIKey, http.StatusCreated)
	require.NoError(t, json.Unmarshal(data, &created))
	require.NotEmpty(t, created.Data.ID)
	require.Equal(t, "Jazz", created.Data.Name)
	require.Equal(t, "https://example.com/live", created.Data.StreamURL)
	path := stations + "/" + created.Data.ID
	request(http.MethodPut, path, map[string]string{"name": "Changed", "stream_url": "ftp://example.com"}, app.Config.APIKey, http.StatusBadRequest)
	var listed struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(request(http.MethodGet, stations, nil, app.Config.APIKey, http.StatusOK), &listed))
	require.Len(t, listed.Data, 1)
	require.Equal(t, "Jazz", listed.Data[0].Name)
	request(http.MethodPut, path, map[string]string{"name": "Evening Jazz", "stream_url": "https://example.com/new"}, app.Config.APIKey, http.StatusOK)
	require.NoError(t, json.Unmarshal(request(http.MethodGet, stations, nil, app.Config.APIKey, http.StatusOK), &listed))
	require.Len(t, listed.Data, 1)
	require.Equal(t, "Evening Jazz", listed.Data[0].Name)
	request(http.MethodDelete, path, nil, app.Config.APIKey, http.StatusNoContent)
	require.NoError(t, json.Unmarshal(request(http.MethodGet, stations, nil, app.Config.APIKey, http.StatusOK), &listed))
	require.Empty(t, listed.Data)
}
