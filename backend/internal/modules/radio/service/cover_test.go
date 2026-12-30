package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	filemocks "github.com/larb26656/My-sound/backend/internal/modules/file/api/mocks"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
	repomocks "github.com/larb26656/My-sound/backend/internal/modules/radio/repository/mocks"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/service"
	txmocks "github.com/larb26656/My-sound/backend/internal/platform/database/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type coverFixture struct {
	svc     *service.Service
	station *domain.RadioStation
	repo    *repomocks.MockRepository
	files   *filemocks.MockFiles
	tx      *txmocks.MockTransactor
}

func newCoverFixture(t *testing.T) coverFixture {
	t.Helper()
	ctrl := gomock.NewController(t)
	station, err := domain.NewRadioStation("Jazz", "https://example.com/live", time.Unix(0, 0))
	require.NoError(t, err)
	repo, files, tx := repomocks.NewMockRepository(ctrl), filemocks.NewMockFiles(ctrl), txmocks.NewMockTransactor(ctrl)
	return coverFixture{service.New(repo).WithFiles(files, tx), station, repo, files, tx}
}

func (f coverFixture) transaction() {
	f.tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
}

func (f coverFixture) location() fileapi.Location {
	return fileapi.Location{Bucket: "public", ObjectKey: "radio-stations/" + f.station.ID() + "/cover/new"}
}

func TestCoverURL(t *testing.T) {
	t.Run("returns nil for a nil ID", func(t *testing.T) {
		f := newCoverFixture(t)
		url, err := f.svc.CoverURL(t.Context(), nil)
		require.NoError(t, err)
		require.Nil(t, url)
	})
	t.Run("returns the file URL", func(t *testing.T) {
		f := newCoverFixture(t)
		id, url := "file-id", "/covers/file-id"
		f.files.EXPECT().CoverURL(gomock.Any(), &id).Return(&url, nil)
		got, err := f.svc.CoverURL(t.Context(), &id)
		require.NoError(t, err)
		require.Equal(t, &url, got)
	})
	t.Run("propagates file errors", func(t *testing.T) {
		f := newCoverFixture(t)
		id := "file-id"
		failure := errors.New("URL failure")
		f.files.EXPECT().CoverURL(gomock.Any(), &id).Return(nil, failure)
		_, err := f.svc.CoverURL(t.Context(), &id)
		require.ErrorIs(t, err, failure)
	})
}

func TestStartCoverUpload(t *testing.T) {
	t.Run("starts a webp upload for the station", func(t *testing.T) {
		f := newCoverFixture(t)
		id := f.station.ID()
		f.repo.EXPECT().GetByID(gomock.Any(), id).Return(f.station, nil)
		f.files.EXPECT().StartUpload(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, in fileapi.StartUploadInput) (fileapi.Upload, error) {
			require.Equal(t, "public", in.Bucket)
			prefix := "radio-stations/" + id + "/cover/"
			require.True(t, len(in.ObjectKey) > len(prefix))
			require.Equal(t, prefix, in.ObjectKey[:len(prefix)])
			_, err := uuid.Parse(in.ObjectKey[len(prefix):])
			require.NoError(t, err)
			require.Equal(t, "cover.webp", in.OriginalName)
			require.Equal(t, []string{"image/webp"}, in.AllowedMediaTypes)
			require.Equal(t, "cover-webp", in.ValidatorID)
			require.Equal(t, int64(5<<20), in.ByteLimit)
			return fileapi.Upload{FileID: "new"}, nil
		})
		upload, err := f.svc.StartCoverUpload(t.Context(), id, "cover.webp")
		require.NoError(t, err)
		require.Equal(t, "new", upload.FileID)
	})
	for _, stage := range []string{"lookup", "upload"} {
		t.Run("propagates "+stage+" errors", func(t *testing.T) {
			f := newCoverFixture(t)
			failure := errors.New(stage)
			if stage == "lookup" {
				f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(nil, failure)
			} else {
				f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil)
				f.files.EXPECT().StartUpload(gomock.Any(), gomock.Any()).Return(fileapi.Upload{}, failure)
			}
			_, err := f.svc.StartCoverUpload(t.Context(), f.station.ID(), "cover.webp")
			require.ErrorIs(t, err, failure)
		})
	}
}

func TestConfirmCoverUpload(t *testing.T) {
	t.Run("replaces old cover and repeats idempotently", func(t *testing.T) {
		f := newCoverFixture(t)
		old := "old"
		f.station.SetCoverFileID(&old)
		for i := 0; i < 2; i++ {
			f.transaction()
			f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil)
			f.files.EXPECT().GetLocation(gomock.Any(), "new").Return(f.location(), nil)
			f.files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{}, nil)
		}
		f.repo.EXPECT().Update(gomock.Any(), f.station).Return(nil).Times(1)
		f.files.EXPECT().MarkDeleted(gomock.Any(), "old").Return(nil).Times(1)
		require.NoError(t, f.svc.ConfirmCoverUpload(t.Context(), f.station.ID(), "new"))
		require.Equal(t, "new", *f.station.CoverFileID())
		require.NoError(t, f.svc.ConfirmCoverUpload(t.Context(), f.station.ID(), "new"))
	})
	for _, tc := range []struct{ name, bucket, key string }{{"wrong bucket", "private", "new"}, {"nested object", "public", "nested/new"}, {"traversal", "public", "../other"}, {"other station", "public", "other-station"}} {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			f := newCoverFixture(t)
			f.transaction()
			f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil)
			loc := f.location()
			loc.Bucket = tc.bucket
			if tc.key == "other-station" {
				loc.ObjectKey = "radio-stations/other/cover/new"
			} else {
				loc.ObjectKey = "radio-stations/" + f.station.ID() + "/cover/" + tc.key
			}
			f.files.EXPECT().GetLocation(gomock.Any(), "new").Return(loc, nil)
			require.Error(t, f.svc.ConfirmCoverUpload(t.Context(), f.station.ID(), "new"))
			require.Nil(t, f.station.CoverFileID())
		})
	}
	t.Run("does not attach rejected content", func(t *testing.T) {
		f := newCoverFixture(t)
		f.transaction()
		f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil)
		f.files.EXPECT().GetLocation(gomock.Any(), "new").Return(f.location(), nil)
		f.files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{RejectionReason: "invalid image"}, nil)
		require.ErrorContains(t, f.svc.ConfirmCoverUpload(t.Context(), f.station.ID(), "new"), "invalid image")
		require.Nil(t, f.station.CoverFileID())
	})
	for _, stage := range []string{"lookup", "location", "confirm", "update", "delete"} {
		t.Run("propagates "+stage+" errors", func(t *testing.T) {
			f := newCoverFixture(t)
			failure := errors.New(stage)
			old := "old"
			f.station.SetCoverFileID(&old)
			f.transaction()
			if stage == "lookup" {
				f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(nil, failure)
			} else {
				f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil)
				if stage == "location" {
					f.files.EXPECT().GetLocation(gomock.Any(), "new").Return(fileapi.Location{}, failure)
				} else {
					f.files.EXPECT().GetLocation(gomock.Any(), "new").Return(f.location(), nil)
					if stage == "confirm" {
						f.files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{}, failure)
					} else {
						f.files.EXPECT().Confirm(gomock.Any(), "new").Return(fileapi.Confirmation{}, nil)
						if stage == "update" {
							f.repo.EXPECT().Update(gomock.Any(), f.station).Return(failure)
						} else {
							f.repo.EXPECT().Update(gomock.Any(), f.station).Return(nil)
							f.files.EXPECT().MarkDeleted(gomock.Any(), old).Return(failure)
						}
					}
				}
			}
			require.ErrorIs(t, f.svc.ConfirmCoverUpload(t.Context(), f.station.ID(), "new"), failure)
		})
	}
}

func TestRemoveCover(t *testing.T) {
	t.Run("removes a cover and repeats without deleting again", func(t *testing.T) {
		f := newCoverFixture(t)
		old := "old"
		f.station.SetCoverFileID(&old)
		f.transaction()
		f.transaction()
		f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil).Times(2)
		f.repo.EXPECT().Update(gomock.Any(), f.station).Return(nil).Times(2)
		f.files.EXPECT().MarkDeleted(gomock.Any(), old).Return(nil)
		require.NoError(t, f.svc.RemoveCover(t.Context(), f.station.ID()))
		require.Nil(t, f.station.CoverFileID())
		require.NoError(t, f.svc.RemoveCover(t.Context(), f.station.ID()))
	})
	for _, stage := range []string{"lookup", "update", "delete"} {
		t.Run("propagates "+stage+" errors", func(t *testing.T) {
			f := newCoverFixture(t)
			failure := errors.New(stage)
			old := "old"
			f.station.SetCoverFileID(&old)
			f.transaction()
			if stage == "lookup" {
				f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(nil, failure)
			} else {
				f.repo.EXPECT().GetByID(gomock.Any(), f.station.ID()).Return(f.station, nil)
				if stage == "update" {
					f.repo.EXPECT().Update(gomock.Any(), f.station).Return(failure)
				} else {
					f.repo.EXPECT().Update(gomock.Any(), f.station).Return(nil)
					f.files.EXPECT().MarkDeleted(gomock.Any(), old).Return(failure)
				}
			}
			require.ErrorIs(t, f.svc.RemoveCover(t.Context(), f.station.ID()), failure)
		})
	}
}
