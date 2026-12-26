package file_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/larb26656/plot/backend/internal/modules/file"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestUploadStoresObject(t *testing.T) {
	db := testkit.NewDatabase(t)
	service, err := file.New(db, file.Config{Root: t.TempDir()})
	require.NoError(t, err)
	upload, err := service.Start(context.Background(), file.StartRequest{Bucket: file.Public, Key: "tracks/เพลง 1.mp3", OriginalName: "เพลง 1.mp3", AllowedMediaTypes: []string{"audio/mpeg"}})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("audio"))
	response := httptest.NewRecorder()
	service.ServeHTTP(response, req)
	require.Equal(t, http.StatusCreated, response.Code)
}

func TestStartRejectsInvalidAndDuplicateLocations(t *testing.T) {
	db := testkit.NewDatabase(t)
	service, err := file.New(db, file.Config{Root: t.TempDir()})
	require.NoError(t, err)
	req := file.StartRequest{Bucket: file.Private, Key: "../outside", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}}
	_, err = service.Start(context.Background(), req)
	require.Error(t, err)
	req.Key = "a/b"
	_, err = service.Start(context.Background(), req)
	require.NoError(t, err)
	_, err = service.Start(context.Background(), req)
	require.Error(t, err)
}

func TestUploadRetriesAndPreservesFirstObjectAcrossRestart(t *testing.T) {
	db := testkit.NewDatabase(t)
	root := t.TempDir()
	service, err := file.New(db, file.Config{Root: root, ByteLimit: 5})
	require.NoError(t, err)
	upload, err := service.Start(context.Background(), file.StartRequest{Bucket: file.Private, Key: "hello world/音", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	send := func(data string, length int64) int {
		req := httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString(data))
		req.ContentLength = length
		response := httptest.NewRecorder()
		service.ServeHTTP(response, req)
		return response.Code
	}
	require.Equal(t, http.StatusRequestEntityTooLarge, send("123456", -1))
	require.Equal(t, http.StatusBadRequest, send("12", 3))
	require.Equal(t, http.StatusCreated, send("12345", 5))
	service, err = file.New(db, file.Config{Root: root, ByteLimit: 5})
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, send("abcde", 5))
	contents, err := os.ReadFile(service.ObjectPath(upload.ID))
	require.NoError(t, err)
	require.Equal(t, "12345", string(contents))
}

func TestUploadExpiryAndConcurrentWrites(t *testing.T) {
	db := testkit.NewDatabase(t)
	now := time.Now()
	service, err := file.New(db, file.Config{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	upload, err := service.Start(context.Background(), file.StartRequest{Bucket: file.Public, Key: "x", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}, Lifetime: time.Second})
	require.NoError(t, err)
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() {
			response := httptest.NewRecorder()
			service.ServeHTTP(response, httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("one")))
			codes <- response.Code
		}()
	}
	require.ElementsMatch(t, []int{http.StatusCreated, http.StatusConflict}, []int{<-codes, <-codes})
	now = now.Add(time.Second)
	response := httptest.NewRecorder()
	service.ServeHTTP(response, httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("two")))
	require.Equal(t, http.StatusNotFound, response.Code)
}
