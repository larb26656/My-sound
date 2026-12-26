package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/order/domain"
	"github.com/larb26656/plot/backend/internal/modules/order/repository"
	productapi "github.com/larb26656/plot/backend/internal/modules/product/api"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

// Clock supplies the current time for Order timestamps.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

// Service handles Order validation, Product snapshots through the product
// module api, and persistence.
type Service struct {
	repo     repository.Repository
	products productapi.Reader
	db       database.Transactor
	clock    Clock
}

func New(repo repository.Repository, products productapi.Reader, db database.Transactor) *Service {
	return &Service{repo: repo, products: products, db: db, clock: realClock{}}
}

// WithClock overrides the clock (tests).
func (s *Service) WithClock(clock Clock) *Service {
	s.clock = clock
	return s
}

// List returns every Order, newest first.
func (s *Service) List(ctx context.Context) ([]domain.Order, error) {
	orders, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

// Get returns one Order by ID.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	return s.repo.Get(ctx, id)
}

// Create validates the requested lines, snapshots each Product through the
// product module api, and stores a new Order. The write succeeds only when
// every referenced Product exists.
func (s *Service) Create(ctx context.Context, in OrderInput) (*domain.Order, error) {
	items, err := s.resolveItems(ctx, in.Items)
	if err != nil {
		return nil, err
	}
	order := domain.NewOrder(items, s.clock.Now())
	if err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		return s.repo.Create(ctx, order)
	}); err != nil {
		return nil, fmt.Errorf("persist order: %w", err)
	}
	return order, nil
}

// Update validates the requested lines, snapshots each Product again, and
// replaces the Items of an existing Order. The write succeeds only when
// every referenced Product exists.
func (s *Service) Update(ctx context.Context, id uuid.UUID, in OrderInput) (*domain.Order, error) {
	items, err := s.resolveItems(ctx, in.Items)
	if err != nil {
		return nil, err
	}
	order, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	order.ReplaceItems(items, s.clock.Now())
	if err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		return s.repo.Update(ctx, order)
	}); err != nil {
		return nil, fmt.Errorf("persist order: %w", err)
	}
	return order, nil
}

// Delete removes an Order. Missing Orders stay missing.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// resolveItems validates the requested lines and snapshots every referenced
// Product through the product module api. Product lookups never touch the
// product module storage; failures carry the product api error.
func (s *Service) resolveItems(ctx context.Context, inputs []ItemInput) ([]domain.Item, error) {
	if len(inputs) == 0 {
		return nil, domain.ErrInvalidOrder.New("at least one item is required")
	}
	items := make([]domain.Item, 0, len(inputs))
	snapshots := make(map[uuid.UUID]productapi.ProductView, len(inputs))
	for _, in := range inputs {
		if in.ProductID == uuid.Nil {
			return nil, domain.ErrInvalidOrder.New("item product id is required")
		}
		if in.Quantity < 1 {
			return nil, domain.ErrInvalidOrder.New("item quantity must be at least 1")
		}
		view, ok := snapshots[in.ProductID]
		if !ok {
			var err error
			view, err = s.products.Get(ctx, in.ProductID)
			if err != nil {
				return nil, fmt.Errorf("resolve product %s: %w", in.ProductID, err)
			}
			snapshots[in.ProductID] = view
		}
		items = append(items, domain.Item{
			ProductID:         view.ID,
			ProductName:       view.Name,
			ProductPriceCents: view.PriceCents,
			Quantity:          in.Quantity,
		})
	}
	return items, nil
}
