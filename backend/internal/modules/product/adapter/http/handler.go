package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/product/domain"
	"github.com/larb26656/plot/backend/internal/modules/product/service"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
)

// Handler exposes Product CRUD routes.
type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("", h.list)
	r.POST("", h.create)
	r.GET("/:id", h.get)
	r.PATCH("/:id", h.update)
	r.DELETE("/:id", h.delete)
}

// @Summary List Products
// @Tags Products
// @Produce json
// @Success 200 {object} httpx.SuccessResponse[productListResponse]
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/products [get]
func (h *Handler) list(c *gin.Context) {
	products, err := h.svc.List(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]productResponse, len(products))
	for i := range products {
		out[i] = toProductResponse(&products[i])
	}
	c.JSON(http.StatusOK, httpx.Success(productListResponse{Products: out}))
}

// @Summary Create Product
// @Tags Products
// @Accept json
// @Produce json
// @Param request body productRequest true "Product fields"
// @Success 201 {object} httpx.SuccessResponse[productResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/products [post]
func (h *Handler) create(c *gin.Context) {
	req, ok := bindProduct(c)
	if !ok {
		return
	}
	product, err := h.svc.Create(c.Request.Context(), service.ProductInput{
		Name:        req.Name,
		Description: req.Description,
		PriceCents:  req.PriceCents,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toProductResponse(product)))
}

// @Summary Get Product
// @Tags Products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} httpx.SuccessResponse[productResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/products/{id} [get]
func (h *Handler) get(c *gin.Context) {
	id, ok := productID(c)
	if !ok {
		return
	}
	product, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toProductResponse(product)))
}

// @Summary Update Product
// @Tags Products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param request body productRequest true "Product fields"
// @Success 200 {object} httpx.SuccessResponse[productResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/products/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	id, ok := productID(c)
	if !ok {
		return
	}
	req, ok := bindProduct(c)
	if !ok {
		return
	}
	product, err := h.svc.Update(c.Request.Context(), id, service.ProductInput{
		Name:        req.Name,
		Description: req.Description,
		PriceCents:  req.PriceCents,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toProductResponse(product)))
}

// @Summary Delete Product
// @Tags Products
// @Param id path string true "Product ID"
// @Success 204
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/products/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	id, ok := productID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindProduct(c *gin.Context) (productRequest, bool) {
	var req productRequest
	if !httpx.BindJSON(c, &req) {
		return req, false
	}
	return req, true
}

func productID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(domain.ErrInvalidProduct.New("invalid product id"))
		return uuid.Nil, false
	}
	return id, true
}
