// Module-level HTTP integration for the Product CRUD handler contract.
package http_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	producthttp "github.com/larb26656/plot/backend/internal/modules/product/adapter/http"
	productsqlite "github.com/larb26656/plot/backend/internal/modules/product/adapter/sqlite"
	productsvc "github.com/larb26656/plot/backend/internal/modules/product/service"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
	"github.com/larb26656/plot/backend/internal/testkit"
)

func TestCreateReturnsCreatedProduct(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)

	// Act
	product := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":        "First product",
		"description": "Some text",
		"price_cents": 1990,
	}, http.StatusCreated))

	// Assert
	_, err := uuid.Parse(product.ID)
	require.NoError(t, err)
	require.Equal(t, "First product", product.Name)
	require.Equal(t, "Some text", product.Description)
	require.Equal(t, int64(1990), product.PriceCents)
	require.NotZero(t, product.CreatedAt)
	require.NotZero(t, product.UpdatedAt)
}

func TestCreateRejectsBlankName(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name": " ",
	}, http.StatusBadRequest)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "INVALID_PRODUCT", failure.Code)
}

func TestListReturnsProductsNewestFirst(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)
	first := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{"name": "First"}, http.StatusCreated))
	time.Sleep(2 * time.Millisecond)
	second := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{"name": "Second"}, http.StatusCreated))

	// Act
	list := testkit.DecodeSuccess[productListData](t, testkit.Request(t, router, http.MethodGet, "/api/v1/products", nil, http.StatusOK))

	// Assert
	require.Len(t, list.Products, 2)
	require.Equal(t, second.ID, list.Products[0].ID)
	require.Equal(t, first.ID, list.Products[1].ID)
}

func TestGetReturnsProductByID(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)
	created := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{"name": "Kept", "price_cents": 500}, http.StatusCreated))

	// Act
	product := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodGet, "/api/v1/products/"+created.ID, nil, http.StatusOK))

	// Assert
	require.Equal(t, created.ID, product.ID)
	require.Equal(t, "Kept", product.Name)
	require.Equal(t, int64(500), product.PriceCents)
}

func TestGetMissingProductReturnsNotFound(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodGet, "/api/v1/products/"+uuid.NewString(), nil, http.StatusNotFound)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "PRODUCT_NOT_FOUND", failure.Code)
}

func TestGetRejectsInvalidID(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)

	// Act
	response := testkit.Request(t, router, http.MethodGet, "/api/v1/products/not-a-uuid", nil, http.StatusBadRequest)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "INVALID_PRODUCT", failure.Code)
}

func TestUpdateRewritesProduct(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)
	created := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{"name": "Old"}, http.StatusCreated))

	// Act
	updated := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPatch, "/api/v1/products/"+created.ID, map[string]any{
		"name":        "New",
		"description": "text",
		"price_cents": 700,
	}, http.StatusOK))

	// Assert
	require.Equal(t, created.ID, updated.ID)
	require.Equal(t, "New", updated.Name)
	require.Equal(t, "text", updated.Description)
	require.Equal(t, int64(700), updated.PriceCents)
}

func TestDeleteRemovesProduct(t *testing.T) {
	// Arrange
	router := newProductsRouter(t)
	created := testkit.DecodeSuccess[productData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/products", map[string]any{"name": "Doomed"}, http.StatusCreated))

	// Act
	testkit.Request(t, router, http.MethodDelete, "/api/v1/products/"+created.ID, nil, http.StatusNoContent)
	response := testkit.Request(t, router, http.MethodGet, "/api/v1/products/"+created.ID, nil, http.StatusNotFound)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "PRODUCT_NOT_FOUND", failure.Code)
}

func newProductsRouter(t *testing.T) http.Handler {
	t.Helper()
	pool := testkit.NewDatabase(t)
	svc := productsvc.New(productsqlite.NewRepository(pool))
	r := httpx.NewRouter()
	producthttp.NewHandler(svc).RegisterRoutes(r.Group("/api/v1/products"))
	return r
}

type productData struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceCents  int64     `json:"price_cents"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type productListData struct {
	Products []productData `json:"products"`
}
