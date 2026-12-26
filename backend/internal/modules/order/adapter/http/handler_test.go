// Module-level HTTP integration for the Order CRUD handler contract. Product
// data flows through the product module api, wired the same way as bootstrap.
package http_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	orderhttp "github.com/larb26656/plot/backend/internal/modules/order/adapter/http"
	ordersqlite "github.com/larb26656/plot/backend/internal/modules/order/adapter/sqlite"
	ordersvc "github.com/larb26656/plot/backend/internal/modules/order/service"
	productpublic "github.com/larb26656/plot/backend/internal/modules/product/adapter/publicapi"
	productsqlite "github.com/larb26656/plot/backend/internal/modules/product/adapter/sqlite"
	productsvc "github.com/larb26656/plot/backend/internal/modules/product/service"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
	"github.com/larb26656/plot/backend/internal/testkit"
)

func TestCreateReturnsCreatedOrderWithProductSnapshot(t *testing.T) {
	// Arrange
	router, productID := newOrdersRouter(t)

	// Act
	order := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 2}},
	}, http.StatusCreated))

	// Assert
	_, err := uuid.Parse(order.ID)
	require.NoError(t, err)
	require.Len(t, order.Items, 1)
	require.Equal(t, productID, order.Items[0].ProductID)
	require.Equal(t, "Coffee", order.Items[0].ProductName)
	require.Equal(t, int64(2500), order.Items[0].ProductPriceCents)
	require.Equal(t, 2, order.Items[0].Quantity)
	require.NotZero(t, order.CreatedAt)
	require.NotZero(t, order.UpdatedAt)
}

func TestCreateRejectsMissingProduct(t *testing.T) {
	// Arrange
	router, _ := newOrdersRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": uuid.NewString(), "quantity": 1}},
	}, http.StatusNotFound)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "PRODUCT_NOT_FOUND", failure.Code)
}

func TestCreateRejectsEmptyItems(t *testing.T) {
	// Arrange
	router, _ := newOrdersRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{},
	}, http.StatusBadRequest)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "INVALID_ORDER", failure.Code)
}

func TestListReturnsOrdersNewestFirst(t *testing.T) {
	// Arrange
	router, productID := newOrdersRouter(t)
	first := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 1}},
	}, http.StatusCreated))
	time.Sleep(2 * time.Millisecond)
	second := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 2}},
	}, http.StatusCreated))

	// Act
	list := testkit.DecodeSuccess[orderListData](t, testkit.Request(t, router, http.MethodGet, "/api/v1/orders", nil, http.StatusOK))

	// Assert
	require.Len(t, list.Orders, 2)
	require.Equal(t, second.ID, list.Orders[0].ID)
	require.Equal(t, first.ID, list.Orders[1].ID)
}

func TestGetReturnsOrderByID(t *testing.T) {
	// Arrange
	router, productID := newOrdersRouter(t)
	created := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 1}},
	}, http.StatusCreated))

	// Act
	order := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodGet, "/api/v1/orders/"+created.ID, nil, http.StatusOK))

	// Assert
	require.Equal(t, created.ID, order.ID)
	require.Equal(t, "Coffee", order.Items[0].ProductName)
}

func TestGetMissingOrderReturnsNotFound(t *testing.T) {
	// Arrange
	router, _ := newOrdersRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodGet, "/api/v1/orders/"+uuid.NewString(), nil, http.StatusNotFound)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "ORDER_NOT_FOUND", failure.Code)
}

func TestGetRejectsInvalidID(t *testing.T) {
	// Arrange
	router, _ := newOrdersRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodGet, "/api/v1/orders/not-a-uuid", nil, http.StatusBadRequest)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "INVALID_ORDER", failure.Code)
}

func TestUpdateReplacesOrderItems(t *testing.T) {
	// Arrange
	router, productID := newOrdersRouter(t)
	created := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 1}},
	}, http.StatusCreated))

	// Act
	updated := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPatch, "/api/v1/orders/"+created.ID, map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 3}},
	}, http.StatusOK))

	// Assert
	require.Equal(t, created.ID, updated.ID)
	require.Len(t, updated.Items, 1)
	require.Equal(t, 3, updated.Items[0].Quantity)
}

func TestDeleteRemovesOrder(t *testing.T) {
	// Arrange
	router, productID := newOrdersRouter(t)
	created := testkit.DecodeSuccess[orderData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/orders", map[string]any{
		"items": []map[string]any{{"product_id": productID, "quantity": 1}},
	}, http.StatusCreated))

	// Act
	testkit.Request(t, router, http.MethodDelete, "/api/v1/orders/"+created.ID, nil, http.StatusNoContent)
	response := testkit.Request(t, router, http.MethodGet, "/api/v1/orders/"+created.ID, nil, http.StatusNotFound)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "ORDER_NOT_FOUND", failure.Code)
}

// newOrdersRouter wires the product module through its public api exactly like
// bootstrap does, then returns the router and one created product id.
func newOrdersRouter(t *testing.T) (http.Handler, string) {
	t.Helper()
	pool := testkit.NewDatabase(t)
	productService := productsvc.New(productsqlite.NewRepository(pool))
	product, err := productService.Create(t.Context(), productsvc.ProductInput{Name: "Coffee", PriceCents: 2500})
	require.NoError(t, err)
	orderService := ordersvc.New(ordersqlite.NewRepository(pool), productpublic.NewReader(productService), pool)
	r := httpx.NewRouter()
	orderhttp.NewHandler(orderService).RegisterRoutes(r.Group("/api/v1/orders"))
	return r, product.ID.String()
}

type orderItemData struct {
	ProductID         string `json:"product_id"`
	ProductName       string `json:"product_name"`
	ProductPriceCents int64  `json:"product_price_cents"`
	Quantity          int    `json:"quantity"`
}

type orderData struct {
	ID        string          `json:"id"`
	Items     []orderItemData `json:"items"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type orderListData struct {
	Orders []orderData `json:"orders"`
}
