package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/plot/backend/internal/modules/product/adapter/sqlite"
	"github.com/larb26656/plot/backend/internal/modules/product/domain"
	"github.com/larb26656/plot/backend/internal/modules/product/service"
	"github.com/larb26656/plot/backend/internal/platform/apperr"

	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

func TestCreateStoresProduct(t *testing.T) {
	// Arrange
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	svc := newProductService(t, fixedClock{t: now})

	// Act
	product, err := svc.Create(context.Background(), service.ProductInput{
		Name:        " First product ",
		Description: " useful ",
		PriceCents:  1990,
	})

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, product.ID)
	require.Equal(t, "First product", product.Name)
	require.Equal(t, "useful", product.Description)
	require.Equal(t, int64(1990), product.PriceCents)
	require.Equal(t, now, product.CreatedAt)
	require.Equal(t, now, product.UpdatedAt)
}

func TestCreateRejectsBlankName(t *testing.T) {
	// Arrange
	svc := newProductService(t, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Create(context.Background(), service.ProductInput{Name: "   ", PriceCents: 100})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrInvalidProduct.Code, failure.Code)
}

func TestCreateRejectsLongName(t *testing.T) {
	// Arrange
	svc := newProductService(t, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Create(context.Background(), service.ProductInput{Name: string(make([]byte, 201))})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrInvalidProduct.Code, failure.Code)
}

func TestCreateRejectsNegativePrice(t *testing.T) {
	// Arrange
	svc := newProductService(t, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Create(context.Background(), service.ProductInput{Name: "Cheap", PriceCents: -1})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrInvalidProduct.Code, failure.Code)
}

func TestUpdateRewritesExistingProduct(t *testing.T) {
	// Arrange
	start := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	svc := newProductService(t, fixedClock{t: start})
	product, err := svc.Create(context.Background(), service.ProductInput{Name: "Old name"})
	require.NoError(t, err)

	// Act
	later := start.Add(time.Hour)
	svc.WithClock(fixedClock{t: later})
	updated, err := svc.Update(context.Background(), product.ID, service.ProductInput{
		Name:       "New name",
		PriceCents: 2500,
	})

	// Assert
	require.NoError(t, err)
	require.Equal(t, product.ID, updated.ID)
	require.Equal(t, "New name", updated.Name)
	require.Equal(t, int64(2500), updated.PriceCents)
	require.Equal(t, start, updated.CreatedAt)
	require.Equal(t, later, updated.UpdatedAt)
}

func TestUpdateMissingProductFails(t *testing.T) {
	// Arrange
	svc := newProductService(t, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Update(context.Background(), randomProductID(t), service.ProductInput{Name: "New name"})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrProductNotFound.Code, failure.Code)
}

func TestListOrdersNewestFirst(t *testing.T) {
	// Arrange
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	svc := newProductService(t, fixedClock{t: base})
	first, err := svc.Create(context.Background(), service.ProductInput{Name: "First"})
	require.NoError(t, err)
	svc.WithClock(fixedClock{t: base.Add(time.Hour)})
	second, err := svc.Create(context.Background(), service.ProductInput{Name: "Second"})
	require.NoError(t, err)

	// Act
	products, err := svc.List(context.Background())

	// Assert
	require.NoError(t, err)
	require.Len(t, products, 2)
	require.Equal(t, second.ID, products[0].ID)
	require.Equal(t, first.ID, products[1].ID)
}

func TestGetReturnsStoredProduct(t *testing.T) {
	// Arrange
	svc := newProductService(t, fixedClock{t: time.Now()})
	created, err := svc.Create(context.Background(), service.ProductInput{Name: "Kept", PriceCents: 500})
	require.NoError(t, err)

	// Act
	product, err := svc.Get(context.Background(), created.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, created.ID, product.ID)
	require.Equal(t, "Kept", product.Name)
	require.Equal(t, int64(500), product.PriceCents)
}

func TestDeleteRemovesProduct(t *testing.T) {
	// Arrange
	svc := newProductService(t, fixedClock{t: time.Now()})
	created, err := svc.Create(context.Background(), service.ProductInput{Name: "Doomed"})
	require.NoError(t, err)

	// Act
	err = svc.Delete(context.Background(), created.ID)

	// Assert
	require.NoError(t, err)
	_, err = svc.Get(context.Background(), created.ID)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrProductNotFound.Code, failure.Code)
}

func newProductService(t *testing.T, clock fixedClock) *service.Service {
	t.Helper()
	pool := testkit.NewDatabase(t)
	return service.New(sqlite.NewRepository(pool)).WithClock(clock)
}

func randomProductID(t *testing.T) uuid.UUID {
	t.Helper()
	return uuid.New()
}
