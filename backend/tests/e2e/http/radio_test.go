package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRadioStationLifecycle(t *testing.T) {
	c := newRadioClient(t)
	request := func(method, path string, body any, token string, status int) []byte {
		t.Helper()
		var payload []byte
		if body != nil {
			var err error
			payload, err = json.Marshal(body)
			require.NoError(t, err)
		}
		return c.request(method, path, token, payload, status)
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
	data := request(http.MethodPost, stations, map[string]string{"name": " Jazz ", "stream_url": " https://example.com/live "}, c.token, http.StatusCreated)
	require.NoError(t, json.Unmarshal(data, &created))
	require.NotEmpty(t, created.Data.ID)
	require.Equal(t, "Jazz", created.Data.Name)
	require.Equal(t, "https://example.com/live", created.Data.StreamURL)
	path := stations + "/" + created.Data.ID
	request(http.MethodPut, path, map[string]string{"name": "Changed", "stream_url": "ftp://example.com"}, c.token, http.StatusBadRequest)
	var listed struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(request(http.MethodGet, stations, nil, c.token, http.StatusOK), &listed))
	require.Len(t, listed.Data, 1)
	require.Equal(t, "Jazz", listed.Data[0].Name)
	request(http.MethodPut, path, map[string]string{"name": "Evening Jazz", "stream_url": "https://example.com/new"}, c.token, http.StatusOK)
	require.NoError(t, json.Unmarshal(request(http.MethodGet, stations, nil, c.token, http.StatusOK), &listed))
	require.Len(t, listed.Data, 1)
	require.Equal(t, "Evening Jazz", listed.Data[0].Name)
	request(http.MethodDelete, path, nil, c.token, http.StatusNoContent)
	require.NoError(t, json.Unmarshal(request(http.MethodGet, stations, nil, c.token, http.StatusOK), &listed))
	require.Empty(t, listed.Data)
}
