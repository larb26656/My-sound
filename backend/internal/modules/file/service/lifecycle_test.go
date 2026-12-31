package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/model"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	storemocks "github.com/larb26656/My-sound/backend/internal/modules/file/repository/mocks"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type lifecycleRepo struct {
	repository.Repository
	file    *model.File
	updates int
}

func (r *lifecycleRepo) GetByID(context.Context, string) (*model.File, error) {
	copy := *r.file
	return &copy, nil
}

func (r *lifecycleRepo) UpdateState(_ context.Context, file *model.File) error {
	r.updates++
	r.file = file
	return nil
}

func TestConfirmLeavesPendingWhenPublishFails(t *testing.T) {
	now := time.Now().UTC()
	repo := &lifecycleRepo{file: &model.File{ID: "id", Bucket: "private", ObjectKey: "track/file", OriginalName: "song", AllowedMediaTypes: []string{"image/png"}, ValidatorID: "image", ByteLimit: 10, CreatedAt: now, ConfirmationDeadline: now.Add(time.Hour), State: model.Pending}}
	store := storemocks.NewMockStore(gomock.NewController(t))
	store.EXPECT().Open(gomock.Any(), gomock.Any()).Return(io.NopCloser(strings.NewReader("valid")), nil)
	failure := errors.New("storage unavailable")
	store.EXPECT().Publish(gomock.Any(), gomock.Any(), gomock.Any()).Return(failure)
	svc, err := New(repo, store, Config{Buckets: map[string]bool{"private": false}, Validators: map[string]Validator{"image": func(context.Context, io.Reader) (string, error) { return "image/png", nil }}})
	require.NoError(t, err)
	_, err = svc.Confirm(context.Background(), "id")
	require.ErrorIs(t, err, failure)
	require.Equal(t, model.Pending, repo.file.State)
	require.Zero(t, repo.updates)
}

func TestConfirmRejectsExpiredPendingFileWithoutStorageAccess(t *testing.T) {
	now := time.Now().UTC()
	repo := &lifecycleRepo{file: &model.File{ID: "id", State: model.Pending, ConfirmationDeadline: now}}
	store := storemocks.NewMockStore(gomock.NewController(t))
	svc, err := New(repo, store, Config{Buckets: map[string]bool{"private": false}})
	require.NoError(t, err)
	svc.now = func() time.Time { return now }
	_, err = svc.Confirm(context.Background(), "id")
	errorCode(t, err, apperr.ResourceConflict.Code)
	require.Zero(t, repo.updates)
	require.Equal(t, model.Pending, repo.file.State)
}

func TestConfirmLeavesPendingWhenValidatorFails(t *testing.T) {
	now := time.Now().UTC()
	repo := &lifecycleRepo{file: &model.File{ID: "id", Bucket: "private", ObjectKey: "track/file", AllowedMediaTypes: []string{"image/png"}, ValidatorID: "image", ByteLimit: 10, State: model.Pending, ConfirmationDeadline: now.Add(time.Hour)}}
	store := storemocks.NewMockStore(gomock.NewController(t))
	store.EXPECT().Open(gomock.Any(), gomock.Any()).Return(io.NopCloser(strings.NewReader("valid")), nil)
	failure := errors.New("validator unavailable")
	svc, err := New(repo, store, Config{Buckets: map[string]bool{"private": false}, Validators: map[string]Validator{"image": func(context.Context, io.Reader) (string, error) { return "", failure }}})
	require.NoError(t, err)
	_, err = svc.Confirm(context.Background(), "id")
	require.ErrorIs(t, err, failure)
	require.Zero(t, repo.updates)
	require.Equal(t, model.Pending, repo.file.State)
}
