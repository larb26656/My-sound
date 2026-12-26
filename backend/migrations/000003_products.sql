-- +goose Up
CREATE TABLE IF NOT EXISTS products (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_cents INTEGER NOT NULL,
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL,
    CONSTRAINT products_name_non_empty CHECK (length(trim(name)) > 0),
    CONSTRAINT products_price_non_negative CHECK (price_cents >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS products;
