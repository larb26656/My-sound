package bootstrap_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/plot/backend/internal/modules/file"
	"github.com/stretchr/testify/require"
)

func TestFileUploadIsMountedWithoutAuthentication(t *testing.T) {
	app := newTestApp(t, "secret")
	upload, err := app.Files.Start(context.Background(), file.StartRequest{Bucket: file.Public, Key: "tracks/a", OriginalName: "a", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	response := httptest.NewRecorder()
	app.Router.ServeHTTP(response, httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("data")))
	require.Equal(t, http.StatusCreated, response.Code)
}
