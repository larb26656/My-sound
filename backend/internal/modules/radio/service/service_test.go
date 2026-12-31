package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/model"
	repomocks "github.com/larb26656/My-sound/backend/internal/modules/radio/repository/mocks"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/service"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreate(t *testing.T) {
	t.Run("normalizes and persists a station", func(t *testing.T) {
		repo := repomocks.NewMockRepository(gomock.NewController(t))
		repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, station *model.RadioStation) error {
			require.Equal(t, "Jazz", station.Name)
			require.Equal(t, "https://example.com/live", station.StreamURL)
			require.NotEqual(t, uuid.Nil, uuid.MustParse(station.ID))
			require.Equal(t, time.UTC, station.CreatedAt.Location())
			return nil
		})
		station, err := service.New(repo).Create(t.Context(), service.CreateRadioStationInput{Name: " Jazz ", StreamURL: " https://example.com/live "})
		require.NoError(t, err)
		require.Equal(t, "Jazz", station.Name)
	})
	t.Run("rejects invalid details without writing", func(t *testing.T) {
		repo := repomocks.NewMockRepository(gomock.NewController(t))
		_, err := service.New(repo).Create(t.Context(), service.CreateRadioStationInput{Name: "Jazz", StreamURL: "ftp://example.com"})
		require.ErrorContains(t, err, "Stream URL must be a valid HTTP or HTTPS URL")
	})
}

func TestEdit(t *testing.T) {
	t.Run("invalid details leave the loaded station unchanged", func(t *testing.T) {
		repo := repomocks.NewMockRepository(gomock.NewController(t))
		station := &model.RadioStation{ID: "station", Name: "Original", StreamURL: "https://example.com"}
		repo.EXPECT().GetByID(gomock.Any(), station.ID).Return(station, nil)
		_, err := service.New(repo).Edit(t.Context(), station.ID, service.EditRadioStationInput{Name: "New", StreamURL: "invalid"})
		require.ErrorContains(t, err, "Stream URL must be a valid HTTP or HTTPS URL")
		require.Equal(t, "Original", station.Name)
		require.Equal(t, "https://example.com", station.StreamURL)
	})
}
