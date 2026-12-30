package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
)

type collectionResponse struct {
	ID          string      `json:"id" binding:"required"`
	Name        string      `json:"name" binding:"required"`
	Description *string     `json:"description" binding:"required" extensions:"x-nullable"`
	Type        domain.Type `json:"type" binding:"required"`
	CreatedAt   time.Time   `json:"created_at" binding:"required"`
	UpdatedAt   time.Time   `json:"updated_at" binding:"required"`
}

func toResponse(c *domain.Collection) collectionResponse {
	return collectionResponse{
		ID:          c.ID(),
		Name:        c.Name(),
		Description: c.Description(),
		Type:        c.Type(),
		CreatedAt:   c.CreatedAt(),
		UpdatedAt:   c.UpdatedAt(),
	}
}
