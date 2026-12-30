-- +goose Up
CREATE TABLE collections (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    type TEXT NOT NULL CHECK (type IN ('album', 'show')),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
-- +goose Down
DROP TABLE collections;
