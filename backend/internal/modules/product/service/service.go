package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/product/domain"
	"github.com/larb26656/plot/backend/internal/modules/product/repository"
)

// Clock supplies the current time for Product timestamps.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

// Service handles Product validation and persistence.
type Service struct {
	repo  repository.Repository
	clock Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, clock: realClock{}}
}

// WithClock overrides the clock (tests).
func (s *Service) WithClock(clock Clock) *Service {
	s.clock = clock
	return s
}

// List returns every Product, newest first.
func (s *Service) List(ctx context.Context) ([]domain.Product, error) {
	products, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return products, nil
}

// Get returns one Product by ID.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return s.repo.Get(ctx, id)
}

// Create validates and stores a new Product.
func (s *Service) Create(ctx context.Context, in ProductInput) (*domain.Product, error) {
	name, description, priceCents, err := validate(in)
	if err != nil {
		return nil, err
	}
	product := domain.NewProduct(name, description, priceCents, s.clock.Now())
	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

// Update validates and replaces the fields of an existing Product.
func (s *Service) Update(ctx context.Context, id uuid.UUID, in ProductInput) (*domain.Product, error) {
	name, description, priceCents, err := validate(in)
	if err != nil {
		return nil, err
	}
	product, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	product.Update(name, description, priceCents, s.clock.Now())
	if err := s.repo.Update(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

// Delete removes a Product. Missing Products stay missing. Existing Orders
// keep their Product snapshot.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func validate(in ProductInput) (name string, description string, priceCents int64, err error) {
	name = strings.TrimSpace(in.Name)
	if name == "" {
		return "", "", 0, domain.ErrInvalidProduct.New("name is required")
	}
	if len(name) > 200 {
		return "", "", 0, domain.ErrInvalidProduct.New("name must be at most 200 characters")
	}
	if in.PriceCents < 0 {
		return "", "", 0, domain.ErrInvalidProduct.New("price must be zero or positive")
	}
	return name, strings.TrimSpace(in.Description), in.PriceCents, nil
}
