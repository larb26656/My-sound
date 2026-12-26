package http

import "github.com/google/uuid"

type orderItemRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required,min=1"`
}

type orderRequest struct {
	Items []orderItemRequest `json:"items" binding:"dive"`
}
