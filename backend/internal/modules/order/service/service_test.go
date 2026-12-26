package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/plot/backend/internal/modules/order/adapter/sqlite"
	"github.com/larb26656/plot/backend/internal/modules/order/domain"
	"github.com/larb26656/plot/backend/internal/modules/order/service"
	productapi "github.com/larb26656/plot/backend/internal/modules/product/api"
	productdomain "github.com/larb26656/plot/backend/internal/modules/product/domain"
	"github.com/larb26656/plot/backend/internal/platform/apperr"

	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

// fakeProducts stands in for the product module api.Reader contract.
type fakeProducts struct {
	views map[uuid.UUID]productapi.ProductView
}

func (f *fakeProducts) Get(ctx context.Context, id uuid.UUID) (productapi.ProductView, error) {
	view, ok := f.views[id]
	if !ok {
		return productapi.ProductView{}, productdomain.ErrProductNotFound.Wrap(fmt.Errorf("no product"), "Product not found")
	}
	return view, nil
}

func TestCreateSnapshotsProducts(t *testing.T) {
	// Arrange
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	product := productapi.ProductView{ID: uuid.New(), Name: "Tea", PriceCents: 1200}
	svc := newOrderService(t, &fakeProducts{views: map[uuid.UUID]productapi.ProductView{product.ID: product}}, fixedClock{t: now})

	// Act
	order, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: product.ID, Quantity: 2},
	}})

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, order.ID)
	require.Len(t, order.Items, 1)
	require.Equal(t, product.ID, order.Items[0].ProductID)
	require.Equal(t, "Tea", order.Items[0].ProductName)
	require.Equal(t, int64(1200), order.Items[0].ProductPriceCents)
	require.Equal(t, 2, order.Items[0].Quantity)
	require.Equal(t, now, order.CreatedAt)
	require.Equal(t, now, order.UpdatedAt)
}

func TestCreateRejectsMissingProduct(t *testing.T) {
	// Arrange
	svc := newOrderService(t, &fakeProducts{views: map[uuid.UUID]productapi.ProductView{}}, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: uuid.New(), Quantity: 1},
	}})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, productdomain.ErrProductNotFound.Code, failure.Code)
}

func TestCreateRejectsEmptyItems(t *testing.T) {
	// Arrange
	svc := newOrderService(t, &fakeProducts{views: map[uuid.UUID]productapi.ProductView{}}, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Create(context.Background(), service.OrderInput{})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrInvalidOrder.Code, failure.Code)
}

func TestCreateRejectsBadQuantity(t *testing.T) {
	// Arrange
	product := productapi.ProductView{ID: uuid.New(), Name: "Tea", PriceCents: 1200}
	svc := newOrderService(t, &fakeProducts{views: map[uuid.UUID]productapi.ProductView{product.ID: product}}, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: product.ID, Quantity: 0},
	}})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrInvalidOrder.Code, failure.Code)
}

func TestUpdateReplacesItemsWithFreshSnapshot(t *testing.T) {
	// Arrange
	start := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	productID := uuid.New()
	views := map[uuid.UUID]productapi.ProductView{
		productID: {ID: productID, Name: "Tea", PriceCents: 1200},
	}
	svc := newOrderService(t, &fakeProducts{views: views}, fixedClock{t: start})
	created, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 1},
	}})
	require.NoError(t, err)

	// Act
	later := start.Add(time.Hour)
	views[productID] = productapi.ProductView{ID: productID, Name: "Tea", PriceCents: 1500}
	svc.WithClock(fixedClock{t: later})
	updated, err := svc.Update(context.Background(), created.ID, service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 3},
	}})

	// Assert
	require.NoError(t, err)
	require.Equal(t, created.ID, updated.ID)
	require.Len(t, updated.Items, 1)
	require.Equal(t, int64(1500), updated.Items[0].ProductPriceCents)
	require.Equal(t, 3, updated.Items[0].Quantity)
	require.Equal(t, start, updated.CreatedAt)
	require.Equal(t, later, updated.UpdatedAt)
}

func TestUpdateRejectsMissingProduct(t *testing.T) {
	// Arrange
	productID := uuid.New()
	views := map[uuid.UUID]productapi.ProductView{
		productID: {ID: productID, Name: "Tea", PriceCents: 1200},
	}
	svc := newOrderService(t, &fakeProducts{views: views}, fixedClock{t: time.Now()})
	created, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 1},
	}})
	require.NoError(t, err)
	delete(views, productID)

	// Act
	_, err = svc.Update(context.Background(), created.ID, service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 1},
	}})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, productdomain.ErrProductNotFound.Code, failure.Code)
	// The stored Order keeps its previous lines.
	stored, getErr := svc.Get(context.Background(), created.ID)
	require.NoError(t, getErr)
	require.Len(t, stored.Items, 1)
	require.Equal(t, int64(1200), stored.Items[0].ProductPriceCents)
}

func TestUpdateMissingOrderFails(t *testing.T) {
	// Arrange
	productID := uuid.New()
	views := map[uuid.UUID]productapi.ProductView{
		productID: {ID: productID, Name: "Tea", PriceCents: 1200},
	}
	svc := newOrderService(t, &fakeProducts{views: views}, fixedClock{t: time.Now()})

	// Act
	_, err := svc.Update(context.Background(), uuid.New(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 1},
	}})

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrOrderNotFound.Code, failure.Code)
}

func TestListOrdersNewestFirst(t *testing.T) {
	// Arrange
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	productID := uuid.New()
	views := map[uuid.UUID]productapi.ProductView{
		productID: {ID: productID, Name: "Tea", PriceCents: 1200},
	}
	svc := newOrderService(t, &fakeProducts{views: views}, fixedClock{t: base})
	first, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 1},
	}})
	require.NoError(t, err)
	svc.WithClock(fixedClock{t: base.Add(time.Hour)})
	second, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 2},
	}})
	require.NoError(t, err)

	// Act
	orders, err := svc.List(context.Background())

	// Assert
	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.Equal(t, second.ID, orders[0].ID)
	require.Equal(t, first.ID, orders[1].ID)
}

func TestGetReturnsStoredOrder(t *testing.T) {
	// Arrange
	productID := uuid.New()
	views := map[uuid.UUID]productapi.ProductView{
		productID: {ID: productID, Name: "Tea", PriceCents: 1200},
	}
	svc := newOrderService(t, &fakeProducts{views: views}, fixedClock{t: time.Now()})
	created, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 2},
	}})
	require.NoError(t, err)

	// Act
	order, err := svc.Get(context.Background(), created.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, created.ID, order.ID)
	require.Equal(t, int64(2400), order.TotalCents())
}

func TestDeleteRemovesOrder(t *testing.T) {
	// Arrange
	productID := uuid.New()
	views := map[uuid.UUID]productapi.ProductView{
		productID: {ID: productID, Name: "Tea", PriceCents: 1200},
	}
	svc := newOrderService(t, &fakeProducts{views: views}, fixedClock{t: time.Now()})
	created, err := svc.Create(context.Background(), service.OrderInput{Items: []service.ItemInput{
		{ProductID: productID, Quantity: 1},
	}})
	require.NoError(t, err)

	// Act
	err = svc.Delete(context.Background(), created.ID)

	// Assert
	require.NoError(t, err)
	_, err = svc.Get(context.Background(), created.ID)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, domain.ErrOrderNotFound.Code, failure.Code)
}

func newOrderService(t *testing.T, products productapi.Reader, clock fixedClock) *service.Service {
	t.Helper()
	pool := testkit.NewDatabase(t)
	return service.New(sqlite.NewRepository(pool), products, pool).WithClock(clock)
}
