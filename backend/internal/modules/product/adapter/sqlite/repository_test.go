package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/product/domain"
	"github.com/larb26656/plot/backend/internal/platform/apperr"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestCreateAndGetRoundTrip(t *testing.T) {
	// Arrange
	repo := NewRepository(testkit.NewDatabase(t))
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	product := domain.NewProduct("Tea", "Green", 1200, now)
	require.NoError(t, repo.Create(context.Background(), product))

	// Act
	loaded, err := repo.Get(context.Background(), product.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, product.ID, loaded.ID)
	require.Equal(t, "Tea", loaded.Name)
	require.Equal(t, "Green", loaded.Description)
	require.Equal(t, int64(1200), loaded.PriceCents)
	require.Equal(t, now, loaded.CreatedAt)
	require.Equal(t, now, loaded.UpdatedAt)
}

func TestGetMissingProductFails(t *testing.T) {
	// Arrange
	repo := NewRepository(testkit.NewDatabase(t))

	// Act
	_, err := repo.Get(context.Background(), uuid.New())

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrProductNotFound.Code, failure.Code)
}

func TestUpdateChangesStoredProduct(t *testing.T) {
	// Arrange
	repo := NewRepository(testkit.NewDatabase(t))
	start := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	product := domain.NewProduct("Old", "", 1000, start)
	require.NoError(t, repo.Create(context.Background(), product))

	// Act
	product.Update("New", "desc", 1500, start.Add(time.Hour))
	err := repo.Update(context.Background(), product)

	// Assert
	require.NoError(t, err)
	loaded, err := repo.Get(context.Background(), product.ID)
	require.NoError(t, err)
	require.Equal(t, "New", loaded.Name)
	require.Equal(t, "desc", loaded.Description)
	require.Equal(t, int64(1500), loaded.PriceCents)
	require.Equal(t, start, loaded.CreatedAt)
	require.Equal(t, start.Add(time.Hour), loaded.UpdatedAt)
}

func TestUpdateMissingProductFails(t *testing.T) {
	// Arrange
	repo := NewRepository(testkit.NewDatabase(t))
	product := domain.NewProduct("Ghost", "", 100, time.Now())

	// Act
	err := repo.Update(context.Background(), product)

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrProductNotFound.Code, failure.Code)
}

func TestDeleteRemovesProduct(t *testing.T) {
	// Arrange
	repo := NewRepository(testkit.NewDatabase(t))
	product := domain.NewProduct("Doomed", "", 100, time.Now())
	require.NoError(t, repo.Create(context.Background(), product))

	// Act
	err := repo.Delete(context.Background(), product.ID)

	// Assert
	require.NoError(t, err)
	_, err = repo.Get(context.Background(), product.ID)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrProductNotFound.Code, failure.Code)
}

func TestDeleteMissingProductSucceeds(t *testing.T) {
	// Arrange
	repo := NewRepository(testkit.NewDatabase(t))

	// Act
	err := repo.Delete(context.Background(), uuid.New())

	// Assert
	require.NoError(t, err)
}
