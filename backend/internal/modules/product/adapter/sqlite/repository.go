package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/product/domain"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

// Repository stores Products in SQLite.
type Repository struct {
	q database.Executor
}

func NewRepository(db database.Executor) *Repository { return &Repository{q: db} }

func (r *Repository) Create(ctx context.Context, product *domain.Product) error {
	_, err := r.q.ExecContext(ctx,
		`INSERT INTO products (id, name, description, price_cents, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		product.ID.String(), product.Name, product.Description, product.PriceCents,
		product.CreatedAt.UTC().UnixNano(), product.UpdatedAt.UTC().UnixNano())
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	row := r.q.QueryRowContext(ctx,
		`SELECT id, name, description, price_cents, created_at, updated_at FROM products WHERE id = ?`,
		id.String())
	product, err := scanProduct(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrProductNotFound.Wrap(err, "Product not found")
	}
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *Repository) List(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT id, name, description, price_cents, created_at, updated_at FROM products ORDER BY updated_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var products []domain.Product
	for rows.Next() {
		product, err := scanProduct(rows.Scan)
		if err != nil {
			return nil, err
		}
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	return products, nil
}

func (r *Repository) Update(ctx context.Context, product *domain.Product) error {
	res, err := r.q.ExecContext(ctx,
		`UPDATE products SET name = ?, description = ?, price_cents = ?, updated_at = ? WHERE id = ?`,
		product.Name, product.Description, product.PriceCents, product.UpdatedAt.UTC().UnixNano(), product.ID.String())
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update product rows: %w", err)
	}
	if n == 0 {
		return domain.ErrProductNotFound.New("Product not found")
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.q.ExecContext(ctx, `DELETE FROM products WHERE id = ?`, id.String())
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

func scanProduct(scan func(dest ...any) error) (*domain.Product, error) {
	var (
		rawID, name, description string
		priceCents               int64
		createdAt, updated       int64
	)
	if err := scan(&rawID, &name, &description, &priceCents, &createdAt, &updated); err != nil {
		return nil, err
	}
	id, err := uuid.Parse(rawID)
	if err != nil {
		return nil, fmt.Errorf("parse product id: %w", err)
	}
	return &domain.Product{
		ID:          id,
		Name:        name,
		Description: description,
		PriceCents:  priceCents,
		CreatedAt:   unixTime(createdAt),
		UpdatedAt:   unixTime(updated),
	}, nil
}

func unixTime(ns int64) time.Time { return time.Unix(0, ns).UTC() }
