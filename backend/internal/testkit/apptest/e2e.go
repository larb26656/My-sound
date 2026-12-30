package apptest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// NetworkClient sends HTTP requests to an assembled app over a local TCP listener.
type NetworkClient struct {
	t       *testing.T
	baseURL string
	client  *http.Client
	apiKey  string
}

// NewNetworkClient constructs the production app and serves it on a local listener.
func NewNetworkClient(t *testing.T) NetworkClient {
	t.Helper()
	app := NewApp(t)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	require.NotEmpty(t, server.URL)
	return NetworkClient{t: t, baseURL: server.URL, client: server.Client(), apiKey: app.Config.APIKey}
}

// JSON sends an authenticated JSON request and checks the status.
func (c NetworkClient) JSON(method, path string, body any, status int) *http.Response {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(c.t, err)
		reader = bytes.NewReader(raw)
	}
	request, err := http.NewRequest(method, c.baseURL+path, reader)
	require.NoError(c.t, err)
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.client.Do(request)
	require.NoError(c.t, err)
	if response.StatusCode != status {
		require.Equal(c.t, status, response.StatusCode, ReadNetworkBody(c.t, response))
	}
	return response
}

// Put uploads bytes to a relative or absolute media URL.
func (c NetworkClient) Put(rawURL string, body []byte) *http.Response {
	c.t.Helper()
	request, err := http.NewRequest(http.MethodPut, c.Absolute(rawURL), bytes.NewReader(body))
	require.NoError(c.t, err)
	response, err := c.client.Do(request)
	require.NoError(c.t, err)
	return response
}

// Get reads a relative or absolute URL, optionally with extra headers.
func (c NetworkClient) Get(rawURL string, headers map[string]string) *http.Response {
	c.t.Helper()
	request, err := http.NewRequest(http.MethodGet, c.Absolute(rawURL), nil)
	require.NoError(c.t, err)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := c.client.Do(request)
	require.NoError(c.t, err)
	return response
}

// Absolute resolves a relative media URL against the listener origin.
func (c NetworkClient) Absolute(raw string) string {
	c.t.Helper()
	parsed, err := url.Parse(raw)
	require.NoError(c.t, err)
	if parsed.IsAbs() {
		return raw
	}
	base, err := url.Parse(c.baseURL)
	require.NoError(c.t, err)
	return base.ResolveReference(parsed).String()
}

// DecodeNetworkSuccess unwraps a successful JSON API envelope from a network response.
func DecodeNetworkSuccess[T any](t *testing.T, response *http.Response) T {
	t.Helper()
	defer func() { require.NoError(t, response.Body.Close()) }()
	var envelope struct {
		Success bool `json:"success"`
		Data    T    `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.True(t, envelope.Success)
	return envelope.Data
}

// ReadNetworkBody reads and closes a network response body.
func ReadNetworkBody(t *testing.T, response *http.Response) string {
	t.Helper()
	defer func() { require.NoError(t, response.Body.Close()) }()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return string(body)
}
