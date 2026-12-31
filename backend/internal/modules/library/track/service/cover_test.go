package service

import (
	"context"
	"errors"
	"testing"
	"time"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	filemocks "github.com/larb26656/My-sound/backend/internal/modules/file/api/mocks"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	repomocks "github.com/larb26656/My-sound/backend/internal/modules/library/track/repository/mocks"
	txmocks "github.com/larb26656/My-sound/backend/internal/platform/database/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestConfirmCoverOwnershipAndReplacement(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		location             fileapi.Location
		old                  string
		saveError            error
		wantError            bool
		wantSave, wantDelete bool
	}{
		{name: "wrong owner", location: fileapi.Location{Bucket: "public", ObjectKey: "tracks/other/cover/file"}, wantError: true},
		{name: "same file is idempotent", location: fileapi.Location{Bucket: "public", ObjectKey: "tracks/track/cover/file"}, old: "file"},
		{name: "replacement deletes previous file", location: fileapi.Location{Bucket: "public", ObjectKey: "tracks/track/cover/file"}, old: "old", wantSave: true, wantDelete: true},
		{name: "failed save does not delete previous file", location: fileapi.Location{Bucket: "public", ObjectKey: "tracks/track/cover/file"}, old: "old", saveError: errors.New("save failed"), wantSave: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			ctrl := gomock.NewController(t)
			repo := repomocks.NewMockRepository(ctrl)
			files := filemocks.NewMockFiles(ctrl)
			tx := txmocks.NewMockTransactor(ctrl)
			tx.EXPECT().WithinTransaction(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
			track := &domain.Track{ID: "track", State: domain.Draft}
			if tc.old != "" {
				track.CoverFileID = &tc.old
			}
			repo.EXPECT().GetByID(ctx, "track").Return(track, nil)
			files.EXPECT().GetLocation(ctx, "file").Return(tc.location, nil)
			if tc.location.ObjectKey == "tracks/track/cover/file" {
				files.EXPECT().Confirm(ctx, "file").Return(fileapi.Confirmation{}, nil)
			}
			if tc.wantSave {
				repo.EXPECT().UpdateCover(ctx, gomock.Any()).DoAndReturn(func(_ context.Context, saved *domain.Track) error {
					require.Equal(t, "file", *saved.CoverFileID)
					require.Nil(t, saved.CoverKey)
					return tc.saveError
				})
			}
			if tc.wantDelete {
				files.EXPECT().MarkDeleted(ctx, "old").Return(nil)
			}
			svc := New(repo, nil).WithFiles(files, tx)
			svc.now = func() time.Time { return time.Unix(1, 0) }
			_, err := svc.ConfirmCoverUpload(ctx, "track", "file")
			if tc.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			if tc.saveError != nil {
				require.ErrorIs(t, err, tc.saveError)
			}
		})
	}
}
