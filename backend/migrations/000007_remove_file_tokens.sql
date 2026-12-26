-- +goose Up
DROP TABLE file_get_tokens;
DROP TABLE file_put_tokens;
-- +goose Down
CREATE TABLE file_put_tokens (
 token TEXT PRIMARY KEY,
 file_id TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
 expires_at INTEGER NOT NULL
);
CREATE TABLE file_get_tokens (
 token TEXT PRIMARY KEY,
 file_id TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
 expires_at INTEGER NOT NULL
);
