package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/order/domain"
)

type orderItemResponse struct {
	ProductID         uuid.UUID `json:"product_id"`
	ProductName       string    `json:"product_name"`
	ProductPriceCents int64     `json:"product_price_cents"`
	Quantity          int       `json:"quantity"`
}

type orderResponse struct {
	ID        uuid.UUID           `json:"id"`
	Items     []orderItemResponse `json:"items"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

func toOrderResponse(order *domain.Order) orderResponse {
	items := make([]orderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = orderItemResponse{
			ProductID:         item.ProductID,
			ProductName:       item.ProductName,
			ProductPriceCents: item.ProductPriceCents,
			Quantity:          item.Quantity,
		}
	}
	return orderResponse{
		ID:        order.ID,
		Items:     items,
		CreatedAt: order.CreatedAt,
		UpdatedAt: order.UpdatedAt,
	}
}

type orderListResponse struct {
	Orders []orderResponse `json:"orders"`
}
