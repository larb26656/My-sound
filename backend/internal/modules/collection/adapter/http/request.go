package http

import "github.com/larb26656/My-sound/backend/internal/modules/collection/domain"

type createCollectionRequest struct {
	Name        string      `json:"name" binding:"required"`
	Description *string     `json:"description" extensions:"x-nullable"`
	Type        domain.Type `json:"type" binding:"required"`
}
