// Package publicapi adapts the product service to the product api contract
// that other modules consume. It is the only place product internals meet
// the public boundary; callers never touch product storage directly.
package publicapi

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/product/api"
	"github.com/larb26656/plot/backend/internal/modules/product/service"
)

// Reader exposes Product reads through the product api contract.
type Reader struct {
	svc *service.Service
}

var _ api.Reader = (*Reader)(nil)

// NewReader wraps the product service as an api.Reader.
func NewReader(svc *service.Service) *Reader { return &Reader{svc: svc} }

// Get implements api.Reader.
func (r *Reader) Get(ctx context.Context, id uuid.UUID) (api.ProductView, error) {
	product, err := r.svc.Get(ctx, id)
	if err != nil {
		return api.ProductView{}, fmt.Errorf("read product %s: %w", id, err)
	}
	return api.ProductView{ID: product.ID, Name: product.Name, PriceCents: product.PriceCents}, nil
}
