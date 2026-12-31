package http_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

type radioClient struct {
	t      *testing.T
	server *httptest.Server
	token  string
}

func newRadioClient(t *testing.T) *radioClient {
	t.Helper()
	app := apptest.NewApp(t)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	return &radioClient{t: t, server: server, token: app.Config.APIKey}
}

func (c *radioClient) request(method, path, token string, body []byte, status int) []byte {
	c.t.Helper()
	base, err := url.Parse(c.server.URL)
	require.NoError(c.t, err)
	target, err := base.Parse(path)
	require.NoError(c.t, err)
	require.Equal(c.t, base.Host, target.Host)
	req, err := http.NewRequest(method, target.String(), bytes.NewReader(body))
	require.NoError(c.t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.server.Client().Do(req)
	require.NoError(c.t, err)
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	require.NoError(c.t, err)
	require.Equal(c.t, status, resp.StatusCode, "%s %s: %s", method, path, data)
	return data
}

func (c *radioClient) json(method, path, token string, body any, status int, out any) {
	c.t.Helper()
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		require.NoError(c.t, err)
	}
	result := c.request(method, path, token, data, status)
	if out != nil {
		require.NoError(c.t, json.Unmarshal(result, out))
	}
}

const radioPath = "/api/v1/radio-stations"

type (
	stationResponse struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	stationList struct {
		Data []struct {
			ID       string  `json:"id"`
			Name     string  `json:"name"`
			CoverURL *string `json:"cover_url"`
		} `json:"data"`
	}
)

func (c *radioClient) createStation(token, name string) string {
	c.t.Helper()
	var result stationResponse
	c.json(http.MethodPost, radioPath, token, map[string]string{"name": name, "stream_url": "https://example.com/live"}, http.StatusCreated, &result)
	require.NotEmpty(c.t, result.Data.ID)
	return result.Data.ID
}

func (c *radioClient) cover(id string) *string {
	c.t.Helper()
	var result stationList
	c.json(http.MethodGet, radioPath, c.token, nil, http.StatusOK, &result)
	for _, station := range result.Data {
		if station.ID == id {
			return station.CoverURL
		}
	}
	c.t.Fatal("station not found in list")
	return nil
}

func (c *radioClient) upload(id string, content []byte) string {
	c.t.Helper()
	var result struct {
		Data struct {
			FileID    string `json:"file_id"`
			UploadURL string `json:"upload_url"`
		} `json:"data"`
	}
	c.json(http.MethodPost, radioPath+"/"+id+"/cover/uploads", c.token, map[string]string{"filename": "cover.webp"}, http.StatusCreated, &result)
	require.NotEmpty(c.t, result.Data.FileID)
	c.request(http.MethodPut, result.Data.UploadURL, "", content, http.StatusCreated)
	return result.Data.FileID
}

func TestRadioAuthentication(t *testing.T) {
	c := newRadioClient(t)
	body := map[string]string{"name": "Jazz", "stream_url": "https://example.com/live"}
	c.json(http.MethodPost, radioPath, "", body, http.StatusUnauthorized, nil)
	var login struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	c.json(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"username": "admin", "password": "secret"}, http.StatusOK, &login)
	require.NotEmpty(t, login.Data.AccessToken)
	id := c.createStation(login.Data.AccessToken, "Jazz")
	path := radioPath + "/" + id
	c.json(http.MethodPut, path, "", map[string]string{"name": "Changed", "stream_url": "https://example.com/new"}, http.StatusUnauthorized, nil)
	c.json(http.MethodDelete, path, "", nil, http.StatusUnauthorized, nil)
	var listed stationList
	c.json(http.MethodGet, radioPath, c.token, nil, http.StatusOK, &listed)
	require.Len(t, listed.Data, 1)
	require.Equal(t, id, listed.Data[0].ID)
	require.Equal(t, "Jazz", listed.Data[0].Name)
}

func TestRadioCoverLifecycle(t *testing.T) {
	c := newRadioClient(t)
	id := c.createStation(c.token, "Jazz")
	other := c.createStation(c.token, "Other")
	path := radioPath + "/" + id
	require.Nil(t, c.cover(id))
	first := c.upload(id, testkit.CoverWebPBytes(t))
	c.json(http.MethodPost, radioPath+"/"+other+"/cover/uploads/"+first+"/confirm", c.token, nil, http.StatusBadRequest, nil)
	require.Nil(t, c.cover(other))
	c.json(http.MethodPost, path+"/cover/uploads/"+first+"/confirm", c.token, nil, http.StatusNoContent, nil)
	firstURL := c.cover(id)
	require.NotNil(t, firstURL)
	c.request(http.MethodGet, *firstURL, "", nil, http.StatusOK)
	c.json(http.MethodPut, path, c.token, map[string]string{"name": "Edited", "stream_url": "https://example.com/live"}, http.StatusOK, nil)
	require.Equal(t, firstURL, c.cover(id))
	invalid := c.upload(id, []byte("invalid"))
	c.json(http.MethodPost, path+"/cover/uploads/"+invalid+"/confirm", c.token, nil, http.StatusBadRequest, nil)
	require.Equal(t, firstURL, c.cover(id))
	second := c.upload(id, testkit.CoverWebPBytes(t))
	c.json(http.MethodPost, path+"/cover/uploads/"+second+"/confirm", c.token, nil, http.StatusNoContent, nil)
	secondURL := c.cover(id)
	require.NotNil(t, secondURL)
	require.NotEqual(t, *firstURL, *secondURL)
	c.request(http.MethodGet, *firstURL, "", nil, http.StatusNotFound)
	c.json(http.MethodDelete, path+"/cover", c.token, nil, http.StatusNoContent, nil)
	require.Nil(t, c.cover(id))
	c.request(http.MethodGet, *secondURL, "", nil, http.StatusNotFound)
	third := c.upload(id, testkit.CoverWebPBytes(t))
	c.json(http.MethodPost, path+"/cover/uploads/"+third+"/confirm", c.token, nil, http.StatusNoContent, nil)
	thirdURL := c.cover(id)
	require.NotNil(t, thirdURL)
	c.json(http.MethodDelete, path, c.token, nil, http.StatusNoContent, nil)
	c.request(http.MethodGet, *thirdURL, "", nil, http.StatusNotFound)
}
