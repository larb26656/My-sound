package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/plot/backend/internal/modules/order/domain"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

// Repository stores Orders and their Items in SQLite.
type Repository struct {
	q database.Executor
}

func NewRepository(db database.Executor) *Repository { return &Repository{q: db} }

func (r *Repository) Create(ctx context.Context, order *domain.Order) error {
	_, err := r.q.ExecContext(ctx,
		`INSERT INTO orders (id, created_at, updated_at) VALUES (?, ?, ?)`,
		order.ID.String(), order.CreatedAt.UTC().UnixNano(), order.UpdatedAt.UTC().UnixNano())
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	return r.insertItems(ctx, order)
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	row := r.q.QueryRowContext(ctx,
		`SELECT id, created_at, updated_at FROM orders WHERE id = ?`,
		id.String())
	order, err := scanOrder(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrOrderNotFound.Wrap(err, "Order not found")
	}
	if err != nil {
		return nil, err
	}
	items, err := r.listItems(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	order.Items = items
	return order, nil
}

func (r *Repository) List(ctx context.Context) ([]domain.Order, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT id, created_at, updated_at FROM orders ORDER BY updated_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var orders []domain.Order
	for rows.Next() {
		order, err := scanOrder(rows.Scan)
		if err != nil {
			return nil, err
		}
		orders = append(orders, *order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	for i := range orders {
		items, err := r.listItems(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}
	return orders, nil
}

func (r *Repository) Update(ctx context.Context, order *domain.Order) error {
	res, err := r.q.ExecContext(ctx,
		`UPDATE orders SET updated_at = ? WHERE id = ?`,
		order.UpdatedAt.UTC().UnixNano(), order.ID.String())
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update order rows: %w", err)
	}
	if n == 0 {
		return domain.ErrOrderNotFound.New("Order not found")
	}
	if _, err := r.q.ExecContext(ctx, `DELETE FROM order_items WHERE order_id = ?`, order.ID.String()); err != nil {
		return fmt.Errorf("replace order items: %w", err)
	}
	return r.insertItems(ctx, order)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.q.ExecContext(ctx, `DELETE FROM orders WHERE id = ?`, id.String())
	if err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	return nil
}

func (r *Repository) insertItems(ctx context.Context, order *domain.Order) error {
	for seq, item := range order.Items {
		_, err := r.q.ExecContext(ctx,
			`INSERT INTO order_items (id, order_id, seq, product_id, product_name, product_price_cents, quantity) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			item.ID.String(), order.ID.String(), seq+1, item.ProductID.String(),
			item.ProductName, item.ProductPriceCents, item.Quantity)
		if err != nil {
			return fmt.Errorf("create order item: %w", err)
		}
	}
	return nil
}

func (r *Repository) listItems(ctx context.Context, orderID uuid.UUID) ([]domain.Item, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT id, product_id, product_name, product_price_cents, quantity FROM order_items WHERE order_id = ? ORDER BY seq`,
		orderID.String())
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []domain.Item
	for rows.Next() {
		var (
			rawItemID, rawProductID, productName string
			priceCents                           int64
			quantity                             int
		)
		if err := rows.Scan(&rawItemID, &rawProductID, &productName, &priceCents, &quantity); err != nil {
			return nil, err
		}
		itemID, err := uuid.Parse(rawItemID)
		if err != nil {
			return nil, fmt.Errorf("parse order item id: %w", err)
		}
		productID, err := uuid.Parse(rawProductID)
		if err != nil {
			return nil, fmt.Errorf("parse order item product id: %w", err)
		}
		items = append(items, domain.Item{
			ID:                itemID,
			ProductID:         productID,
			ProductName:       productName,
			ProductPriceCents: priceCents,
			Quantity:          quantity,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	return items, nil
}

func scanOrder(scan func(dest ...any) error) (*domain.Order, error) {
	var (
		rawID              string
		createdAt, updated int64
	)
	if err := scan(&rawID, &createdAt, &updated); err != nil {
		return nil, err
	}
	id, err := uuid.Parse(rawID)
	if err != nil {
		return nil, fmt.Errorf("parse order id: %w", err)
	}
	return &domain.Order{
		ID:        id,
		CreatedAt: unixTime(createdAt),
		UpdatedAt: unixTime(updated),
	}, nil
}

func unixTime(ns int64) time.Time { return time.Unix(0, ns).UTC() }
