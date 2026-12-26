package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/order/domain"
	"github.com/larb26656/plot/backend/internal/modules/order/service"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
)

// Handler exposes Order CRUD routes.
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

// @Summary List Orders
// @Tags Orders
// @Produce json
// @Success 200 {object} httpx.SuccessResponse[orderListResponse]
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/orders [get]
func (h *Handler) list(c *gin.Context) {
	orders, err := h.svc.List(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]orderResponse, len(orders))
	for i := range orders {
		out[i] = toOrderResponse(&orders[i])
	}
	c.JSON(http.StatusOK, httpx.Success(orderListResponse{Orders: out}))
}

// @Summary Create Order
// @Tags Orders
// @Accept json
// @Produce json
// @Param request body orderRequest true "Order items"
// @Success 201 {object} httpx.SuccessResponse[orderResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/orders [post]
func (h *Handler) create(c *gin.Context) {
	req, ok := bindOrder(c)
	if !ok {
		return
	}
	order, err := h.svc.Create(c.Request.Context(), toOrderInput(req))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toOrderResponse(order)))
}

// @Summary Get Order
// @Tags Orders
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} httpx.SuccessResponse[orderResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/orders/{id} [get]
func (h *Handler) get(c *gin.Context) {
	id, ok := orderID(c)
	if !ok {
		return
	}
	order, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toOrderResponse(order)))
}

// @Summary Update Order
// @Tags Orders
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Param request body orderRequest true "Order items"
// @Success 200 {object} httpx.SuccessResponse[orderResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/orders/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	id, ok := orderID(c)
	if !ok {
		return
	}
	req, ok := bindOrder(c)
	if !ok {
		return
	}
	order, err := h.svc.Update(c.Request.Context(), id, toOrderInput(req))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toOrderResponse(order)))
}

// @Summary Delete Order
// @Tags Orders
// @Param id path string true "Order ID"
// @Success 204
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/orders/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	id, ok := orderID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindOrder(c *gin.Context) (orderRequest, bool) {
	var req orderRequest
	if !httpx.BindJSON(c, &req) {
		return req, false
	}
	return req, true
}

func toOrderInput(req orderRequest) service.OrderInput {
	items := make([]service.ItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = service.ItemInput{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	return service.OrderInput{Items: items}
}

func orderID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(domain.ErrInvalidOrder.New("invalid order id"))
		return uuid.Nil, false
	}
	return id, true
}
