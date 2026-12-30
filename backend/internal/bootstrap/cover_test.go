package bootstrap_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

const coverWebP = "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="

func TestCoverUpload(t *testing.T) {
	for _, kind := range []string{"tracks", "playlists", "collections"} {
		t.Run(kind, func(t *testing.T) {
			app := newTestApp(t, "test-secret")
			defer app.Close()
			request := func(method, path string, body []byte) *httptest.ResponseRecorder {
				t.Helper()
				r := httptest.NewRequest(method, path, bytes.NewReader(body))
				r.Header.Set("Authorization", "Bearer test-secret")
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				app.Router.ServeHTTP(w, r)
				return w
			}
			payload := []byte(`{"title":"Song","artist":"Artist"}`)
			if kind == "playlists" {
				payload = []byte(`{"name":"Mix"}`)
			}
			if kind == "collections" {
				payload = []byte(`{"name":"Album","type":"album"}`)
			}
			created := request(http.MethodPost, "/api/v1/"+kind, payload)
			require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
			var entity struct {
				Data struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(created.Body.Bytes(), &entity))
			base := "/api/v1/" + kind + "/" + entity.Data.ID
			image, err := base64.StdEncoding.DecodeString(coverWebP)
			require.NoError(t, err)
			upload := func(content []byte) string {
				t.Helper()
				w := request(http.MethodPost, base+"/cover/uploads", []byte(`{"filename":"cover.webp"}`))
				require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
				var result struct {
					Data struct {
						ID  string `json:"file_id"`
						URL string `json:"upload_url"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
				require.Equal(t, http.StatusCreated, request(http.MethodPut, result.Data.URL, content).Code)
				return result.Data.ID
			}
			first := upload(image)
			confirm := func(id string) *httptest.ResponseRecorder {
				return request(http.MethodPost, base+"/cover/uploads/"+id+"/confirm", nil)
			}
			require.Equal(t, http.StatusOK, confirm(first).Code)
			issued := func() string {
				t.Helper()
				got := request(http.MethodGet, base, nil)
				require.Equal(t, http.StatusOK, got.Code, got.Body.String())
				var owner struct {
					Data struct {
						CoverURL *string `json:"cover_url"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(got.Body.Bytes(), &owner))
				require.NotNil(t, owner.Data.CoverURL)
				return *owner.Data.CoverURL
			}
			firstURL := issued()
			w := request(http.MethodGet, firstURL, nil)
			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, "public, max-age=86400", w.Header().Get("Cache-Control"))
			require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+first, nil).Code)
			second := upload(image)
			_, err = app.Pool.ExecContext(t.Context(), `CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)
			require.NoError(t, err)
			require.Equal(t, http.StatusInternalServerError, confirm(second).Code)
			require.Equal(t, http.StatusOK, request(http.MethodGet, firstURL, nil).Code)
			require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+first, nil).Code)
			var state string
			require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM files WHERE id = ?`, second).Scan(&state))
			require.Equal(t, "pending", state)
			_, err = app.Pool.ExecContext(t.Context(), `DROP TRIGGER reject_cover`)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, confirm(second).Code)
			require.Equal(t, http.StatusNotFound, request(http.MethodGet, firstURL, nil).Code)
			require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+first, nil).Code)
			secondURL := issued()
			require.Equal(t, http.StatusOK, request(http.MethodGet, secondURL, nil).Code)
			require.Equal(t, http.StatusNoContent, request(http.MethodDelete, base+"/cover", nil).Code)
			require.Equal(t, http.StatusNotFound, request(http.MethodGet, secondURL, nil).Code)
			require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+second, nil).Code)
			invalid := upload([]byte("bad"))
			require.Equal(t, http.StatusBadRequest, confirm(invalid).Code)
			third := upload(image)
			require.Equal(t, http.StatusOK, confirm(third).Code)
			thirdURL := issued()
			require.Equal(t, http.StatusOK, request(http.MethodGet, thirdURL, nil).Code)
			require.Equal(t, http.StatusNoContent, request(http.MethodDelete, base, nil).Code)
			require.Equal(t, http.StatusNotFound, request(http.MethodGet, thirdURL, nil).Code)
			require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+third, nil).Code)
		})
	}
}
