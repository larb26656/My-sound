package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/order/domain"
	productsqlite "github.com/larb26656/plot/backend/internal/modules/product/adapter/sqlite"
	productsvc "github.com/larb26656/plot/backend/internal/modules/product/service"
	"github.com/larb26656/plot/backend/internal/platform/apperr"
	"github.com/larb26656/plot/backend/internal/platform/database"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestCreateAndGetRoundTrip(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)
	product := createProduct(t, pool, "Coffee", 2500)
	items := []domain.Item{{
		ID:                uuid.New(),
		ProductID:         product.ID,
		ProductName:       product.Name,
		ProductPriceCents: product.PriceCents,
		Quantity:          2,
	}}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	order := domain.NewOrder(items, now)
	require.NoError(t, repo.Create(context.Background(), order))

	// Act
	loaded, err := repo.Get(context.Background(), order.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, order.ID, loaded.ID)
	require.Len(t, loaded.Items, 1)
	require.Equal(t, product.ID, loaded.Items[0].ProductID)
	require.Equal(t, "Coffee", loaded.Items[0].ProductName)
	require.Equal(t, int64(2500), loaded.Items[0].ProductPriceCents)
	require.Equal(t, 2, loaded.Items[0].Quantity)
	require.Equal(t, now, loaded.CreatedAt)
	require.Equal(t, now, loaded.UpdatedAt)
}

func TestGetMissingOrderFails(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)

	// Act
	_, err := repo.Get(context.Background(), uuid.New())

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrOrderNotFound.Code, failure.Code)
}

func TestUpdateReplacesStoredItems(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)
	first := createProduct(t, pool, "Tea", 1200)
	second := createProduct(t, pool, "Mug", 900)
	order := domain.NewOrder([]domain.Item{{
		ID:                uuid.New(),
		ProductID:         first.ID,
		ProductName:       first.Name,
		ProductPriceCents: first.PriceCents,
		Quantity:          1,
	}}, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	require.NoError(t, repo.Create(context.Background(), order))

	// Act
	order.ReplaceItems([]domain.Item{{
		ID:                uuid.New(),
		ProductID:         second.ID,
		ProductName:       second.Name,
		ProductPriceCents: second.PriceCents,
		Quantity:          3,
	}}, time.Now())
	err := repo.Update(context.Background(), order)

	// Assert
	require.NoError(t, err)
	loaded, err := repo.Get(context.Background(), order.ID)
	require.NoError(t, err)
	require.Len(t, loaded.Items, 1)
	require.Equal(t, second.ID, loaded.Items[0].ProductID)
	require.Equal(t, "Mug", loaded.Items[0].ProductName)
	require.Equal(t, 3, loaded.Items[0].Quantity)
}

func TestUpdateMissingOrderFails(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)
	order := domain.NewOrder(nil, time.Now())

	// Act
	err := repo.Update(context.Background(), order)

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrOrderNotFound.Code, failure.Code)
}

func TestListReturnsOrdersWithItems(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)
	product := createProduct(t, pool, "Tea", 1200)
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	first := domain.NewOrder([]domain.Item{{
		ID:                uuid.New(),
		ProductID:         product.ID,
		ProductName:       product.Name,
		ProductPriceCents: product.PriceCents,
		Quantity:          1,
	}}, base)
	require.NoError(t, repo.Create(context.Background(), first))
	second := domain.NewOrder(nil, base.Add(time.Hour))
	require.NoError(t, repo.Create(context.Background(), second))

	// Act
	orders, err := repo.List(context.Background())

	// Assert
	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.Equal(t, second.ID, orders[0].ID)
	require.Empty(t, orders[0].Items)
	require.Equal(t, first.ID, orders[1].ID)
	require.Len(t, orders[1].Items, 1)
}

func TestDeleteRemovesOrder(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)
	product := createProduct(t, pool, "Tea", 1200)
	order := domain.NewOrder([]domain.Item{{
		ID:                uuid.New(),
		ProductID:         product.ID,
		ProductName:       product.Name,
		ProductPriceCents: product.PriceCents,
		Quantity:          1,
	}}, time.Now())
	require.NoError(t, repo.Create(context.Background(), order))

	// Act
	err := repo.Delete(context.Background(), order.ID)

	// Assert
	require.NoError(t, err)
	_, err = repo.Get(context.Background(), order.ID)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrOrderNotFound.Code, failure.Code)
}

func TestDeleteMissingOrderSucceeds(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)

	// Act
	err := repo.Delete(context.Background(), uuid.New())

	// Assert
	require.NoError(t, err)
}

type createdProduct struct {
	ID         uuid.UUID
	Name       string
	PriceCents int64
}

func createProduct(t *testing.T, pool *database.Pool, name string, priceCents int64) createdProduct {
	t.Helper()
	svc := productsvc.New(productsqlite.NewRepository(pool))
	product, err := svc.Create(context.Background(), productsvc.ProductInput{Name: name, PriceCents: priceCents})
	require.NoError(t, err)
	return createdProduct{ID: product.ID, Name: product.Name, PriceCents: product.PriceCents}
}
