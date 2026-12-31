package service_test

import (
	"context"
	"errors"
	"testing"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	filemocks "github.com/larb26656/My-sound/backend/internal/modules/file/api/mocks"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
	repomocks "github.com/larb26656/My-sound/backend/internal/modules/playlist/repository/mocks"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	txmocks "github.com/larb26656/My-sound/backend/internal/platform/database/mocks"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestConfirmCoverRules(t *testing.T) {
	t.Run("replaces the cover and repeated confirmation is idempotent", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := repomocks.NewMockRepository(ctrl)
		files := filemocks.NewMockFiles(ctrl)
		tx := txmocks.NewMockTransactor(ctrl)
		old := "old"
		p := &model.Playlist{ID: "mix", CoverFileID: &old}
		tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Times(2)
		repo.EXPECT().Get(gomock.Any(), "mix").Return(p, nil).Times(2)
		files.EXPECT().GetLocation(gomock.Any(), "new").Return(fileapi.Location{Bucket: "public", ObjectKey: "playlists/mix/cover/new"}, nil).Times(2)
		files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{}, nil).Times(2)
		repo.EXPECT().Save(gomock.Any(), p).Return(nil)
		files.EXPECT().MarkDeleted(gomock.Any(), "old").Return(nil)
		svc := service.New(repo, nil, tx).WithFiles(files)
		_, err := svc.ConfirmCoverUpload(t.Context(), "mix", "new")
		require.NoError(t, err)
		_, err = svc.ConfirmCoverUpload(t.Context(), "mix", "new")
		require.NoError(t, err)
		require.Equal(t, "new", *p.CoverFileID)
	})
	t.Run("rejects a file belonging to another playlist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := repomocks.NewMockRepository(ctrl)
		files := filemocks.NewMockFiles(ctrl)
		tx := txmocks.NewMockTransactor(ctrl)
		tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
		repo.EXPECT().Get(gomock.Any(), "mix").Return(&model.Playlist{ID: "mix"}, nil)
		files.EXPECT().GetLocation(gomock.Any(), "new").Return(fileapi.Location{Bucket: "public", ObjectKey: "playlists/other/cover/new"}, nil)
		_, err := service.New(repo, nil, tx).WithFiles(files).ConfirmCoverUpload(t.Context(), "mix", "new")
		require.Error(t, err)
	})
	t.Run("propagates a persistence failure without deleting the previous file", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := repomocks.NewMockRepository(ctrl)
		files := filemocks.NewMockFiles(ctrl)
		tx := txmocks.NewMockTransactor(ctrl)
		old := "old"
		tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
		repo.EXPECT().Get(gomock.Any(), "mix").Return(&model.Playlist{ID: "mix", CoverFileID: &old}, nil)
		files.EXPECT().GetLocation(gomock.Any(), "new").Return(fileapi.Location{Bucket: "public", ObjectKey: "playlists/mix/cover/new"}, nil)
		files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{}, nil)
		failure := errors.New("save failed")
		repo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(failure)
		_, err := service.New(repo, nil, tx).WithFiles(files).ConfirmCoverUpload(t.Context(), "mix", "new")
		require.ErrorIs(t, err, failure)
	})
}

func TestCoverReplacementRollback(t *testing.T) {
	pool := testkit.NewDatabase(t)
	_, err := pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES('old','public','old','old','[]',100,1,1),('new','public','new','new','[]',100,1,1)`)
	require.NoError(t, err)
	repo := playlistsqlite.NewRepository(pool)
	svc := service.New(repo, nil, pool)
	playlist, err := svc.Create(t.Context(), "Mix", nil)
	require.NoError(t, err)
	_, err = pool.Exec(`UPDATE playlists SET cover_file_id='old' WHERE id=?`, playlist.ID)
	require.NoError(t, err)
	files := filemocks.NewMockFiles(gomock.NewController(t))
	files.EXPECT().GetLocation(gomock.Any(), "new").Return(fileapi.Location{Bucket: "public", ObjectKey: "playlists/" + playlist.ID + "/cover/new"}, nil)
	files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{}, nil)
	failure := errors.New("delete failed")
	files.EXPECT().MarkDeleted(gomock.Any(), "old").Return(failure)
	_, err = svc.WithFiles(files).ConfirmCoverUpload(t.Context(), playlist.ID, "new")
	require.ErrorIs(t, err, failure)
	stored, err := repo.Get(t.Context(), playlist.ID)
	require.NoError(t, err)
	require.Equal(t, "old", *stored.CoverFileID)
}

func TestRejectedCoverDoesNotChangePlaylist(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := repomocks.NewMockRepository(ctrl)
	files := filemocks.NewMockFiles(ctrl)
	tx := txmocks.NewMockTransactor(ctrl)
	old := "old"
	playlist := &model.Playlist{ID: "mix", CoverFileID: &old}
	tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
	repo.EXPECT().Get(gomock.Any(), "mix").Return(playlist, nil)
	files.EXPECT().GetLocation(gomock.Any(), "bad").Return(fileapi.Location{Bucket: "public", ObjectKey: "playlists/mix/cover/bad"}, nil)
	files.EXPECT().Confirm(gomock.Any(), "bad").Return(fileapi.Confirmation{RejectionReason: "invalid image"}, nil)
	_, err := service.New(repo, nil, tx).WithFiles(files).ConfirmCoverUpload(t.Context(), "mix", "bad")
	require.ErrorContains(t, err, "invalid image")
	require.Equal(t, "old", *playlist.CoverFileID)
}

func TestDeletePlaylistRetiresCover(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := repomocks.NewMockRepository(ctrl)
	files := filemocks.NewMockFiles(ctrl)
	tx := txmocks.NewMockTransactor(ctrl)
	old := "cover"
	tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
	repo.EXPECT().Get(gomock.Any(), "mix").Return(&model.Playlist{ID: "mix", CoverFileID: &old}, nil)
	repo.EXPECT().Delete(gomock.Any(), "mix").Return(nil)
	files.EXPECT().MarkDeleted(gomock.Any(), old).Return(nil)
	require.NoError(t, service.New(repo, nil, tx).WithFiles(files).Delete(t.Context(), "mix"))
}
