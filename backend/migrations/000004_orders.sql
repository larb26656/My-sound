-- +goose Up
CREATE TABLE IF NOT EXISTS orders (
    id         TEXT PRIMARY KEY,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS order_items (
    id                  TEXT PRIMARY KEY,
    order_id            TEXT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    seq                 INTEGER NOT NULL,
    product_id          TEXT NOT NULL,
    product_name        TEXT NOT NULL,
    product_price_cents INTEGER NOT NULL,
    quantity            INTEGER NOT NULL,
    UNIQUE (order_id, seq),
    CONSTRAINT order_items_seq_positive CHECK (seq > 0),
    CONSTRAINT order_items_quantity_positive CHECK (quantity > 0),
    CONSTRAINT order_items_price_non_negative CHECK (product_price_cents >= 0)
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);

-- +goose Down
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
