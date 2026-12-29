package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/larb26656/plot/backend/internal/modules/track/domain"
	"github.com/larb26656/plot/backend/internal/modules/track/repository/mocks"
	"github.com/larb26656/plot/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreate(t *testing.T) {
	t.Run("CreatesDraftTrack", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		svc := New(repo)
		now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		svc.now = func() time.Time { return now }
		coverKey := "cover"
		var saved *domain.Track
		repo.EXPECT().Create(ctx, gomock.Any()).DoAndReturn(func(_ context.Context, track *domain.Track) error {
			saved = track
			return nil
		})

		// Act
		created, err := svc.Create(ctx, CreateTrackInput{Title: "Title", Artist: "Artist", CoverKey: &coverKey, AudioKey: "audio", DurationSeconds: 10})

		// Assert
		require.NoError(t, err)
		require.Same(t, saved, created)
		require.NotEmpty(t, created.ID)
		require.Equal(t, domain.Draft, created.State)
		require.Equal(t, "Title", created.Title)
		require.Equal(t, "Artist", created.Artist)
		require.Equal(t, &coverKey, created.CoverKey)
		require.Equal(t, "audio", created.AudioKey)
		require.Equal(t, 10, created.DurationSeconds)
		require.Equal(t, now, created.CreatedAt)
	})
	t.Run("RejectsInvalidInput", func(t *testing.T) {
		cases := []struct {
			name  string
			input CreateTrackInput
		}{
			{name: "missing title", input: CreateTrackInput{Artist: "Artist", AudioKey: "audio"}},
			{name: "missing artist", input: CreateTrackInput{Title: "Title", AudioKey: "audio"}},
			{name: "blank title", input: CreateTrackInput{Title: "  ", Artist: "Artist", AudioKey: "audio"}},
			{name: "blank artist", input: CreateTrackInput{Title: "Title", Artist: "  ", AudioKey: "audio"}},
			{name: "blank audio key", input: CreateTrackInput{Title: "Title", Artist: "Artist", AudioKey: "  "}},
			{name: "missing audio key", input: CreateTrackInput{Title: "Title", Artist: "Artist"}},
			{name: "negative duration", input: CreateTrackInput{Title: "Title", Artist: "Artist", AudioKey: "audio", DurationSeconds: -1}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				// Arrange
				repo := mocks.NewMockRepository(gomock.NewController(t))
				svc := New(repo)

				// Act
				_, err := svc.Create(context.Background(), tc.input)

				// Assert
				var failure *apperr.AppError
				require.ErrorAs(t, err, &failure)
				require.Equal(t, apperr.InvalidInput.Code, failure.Code)
			})
		}
	})
	t.Run("WrapsRepositoryError", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		failure := errors.New("repository failure")
		repo.EXPECT().Create(ctx, gomock.Any()).Return(failure)
		svc := New(repo)

		// Act
		_, err := svc.Create(ctx, CreateTrackInput{Title: "Title", Artist: "Artist", AudioKey: "audio"})

		// Assert
		require.ErrorIs(t, err, failure)
	})
}

func TestGetByID(t *testing.T) {
	t.Run("ReturnsTrack", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		track := domain.NewTrack("Title", "Artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		repo.EXPECT().GetByID(ctx, track.ID).Return(track, nil)
		svc := New(repo)

		// Act
		got, err := svc.GetByID(ctx, track.ID)

		// Assert
		require.NoError(t, err)
		require.Same(t, track, got)
	})
	t.Run("ReturnsNotFoundWhenTrackDoesNotExist", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		notFound := apperr.ResourceNotFound.New("Track not found")
		repo.EXPECT().GetByID(ctx, "missing-track").Return(nil, notFound)
		svc := New(repo)

		// Act
		track, err := svc.GetByID(ctx, "missing-track")

		// Assert
		require.Nil(t, track)
		require.ErrorIs(t, err, notFound)
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestEditMetadata(t *testing.T) {
	t.Run("UpdatesTrack", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		track := domain.NewTrack("Title", "Artist", nil, "audio", 10, now)
		repo.EXPECT().GetByID(ctx, track.ID).Return(track, nil)
		repo.EXPECT().UpdateMetadata(ctx, track).DoAndReturn(func(_ context.Context, got *domain.Track) error {
			require.Equal(t, "New title", got.Title)
			require.Equal(t, "New artist", got.Artist)
			require.Equal(t, now.Add(time.Hour), got.UpdatedAt)
			return nil
		})
		svc := New(repo)
		svc.now = func() time.Time { return now.Add(time.Hour) }

		// Act
		updated, err := svc.EditMetadata(ctx, track.ID, EditMetadataInput{Title: "New title", Artist: "New artist"})

		// Assert
		require.NoError(t, err)
		require.Same(t, track, updated)
	})
	t.Run("ReturnsNotFoundWhenTrackDoesNotExist", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		notFound := apperr.ResourceNotFound.New("Track not found")
		repo.EXPECT().GetByID(ctx, "missing-track").Return(nil, notFound)
		repo.EXPECT().UpdateMetadata(gomock.Any(), gomock.Any()).Times(0)
		svc := New(repo)

		// Act
		updated, err := svc.EditMetadata(ctx, "missing-track", EditMetadataInput{Title: "New title", Artist: "New artist"})

		// Assert
		require.Nil(t, updated)
		require.ErrorIs(t, err, notFound)
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
	t.Run("RejectsInvalidInput", func(t *testing.T) {
		cases := []struct {
			name  string
			input EditMetadataInput
		}{
			{name: "missing title", input: EditMetadataInput{Artist: "Artist"}},
			{name: "missing artist", input: EditMetadataInput{Title: "Title"}},
			{name: "blank title", input: EditMetadataInput{Title: "  ", Artist: "Artist"}},
			{name: "blank artist", input: EditMetadataInput{Title: "Title", Artist: "  "}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				// Arrange
				repo := mocks.NewMockRepository(gomock.NewController(t))
				svc := New(repo)

				// Act
				updated, err := svc.EditMetadata(context.Background(), "track-id", tc.input)

				// Assert
				require.Nil(t, updated)
				var failure *apperr.AppError
				require.ErrorAs(t, err, &failure)
				require.Equal(t, apperr.InvalidInput.Code, failure.Code)
			})
		}
	})
	t.Run("WrapsUpdateError", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		track := domain.NewTrack("Title", "Artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		failure := errors.New("repository failure")
		repo.EXPECT().GetByID(ctx, track.ID).Return(track, nil)
		repo.EXPECT().UpdateMetadata(ctx, track).Return(failure)
		svc := New(repo)

		// Act
		updated, err := svc.EditMetadata(ctx, track.ID, EditMetadataInput{Title: "New title", Artist: "New artist"})

		// Assert
		require.Nil(t, updated)
		require.ErrorIs(t, err, failure)
	})
}

func TestMarkReady(t *testing.T) {
	t.Run("UpdatesState", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		track := domain.NewTrack("Title", "Artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		repo.EXPECT().GetByID(ctx, track.ID).Return(track, nil)
		repo.EXPECT().UpdateState(ctx, track).DoAndReturn(func(_ context.Context, got *domain.Track) error {
			require.Equal(t, domain.Ready, got.State)
			return nil
		})
		svc := New(repo)

		// Act
		updated, err := svc.MarkReady(ctx, track.ID)

		// Assert
		require.NoError(t, err)
		require.Same(t, track, updated)
	})
	t.Run("ReturnsNotFoundWhenTrackDoesNotExist", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		notFound := apperr.ResourceNotFound.New("Track not found")
		repo.EXPECT().GetByID(ctx, "missing-track").Return(nil, notFound)
		repo.EXPECT().UpdateState(gomock.Any(), gomock.Any()).Times(0)
		svc := New(repo)

		// Act
		updated, err := svc.MarkReady(ctx, "missing-track")

		// Assert
		require.Nil(t, updated)
		require.ErrorIs(t, err, notFound)
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
	t.Run("WrapsUpdateError", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := mocks.NewMockRepository(gomock.NewController(t))
		track := domain.NewTrack("Title", "Artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		failure := errors.New("repository failure")
		repo.EXPECT().GetByID(ctx, track.ID).Return(track, nil)
		repo.EXPECT().UpdateState(ctx, track).Return(failure)
		svc := New(repo)

		// Act
		updated, err := svc.MarkReady(ctx, track.ID)

		// Assert
		require.Nil(t, updated)
		require.ErrorIs(t, err, failure)
	})
}
