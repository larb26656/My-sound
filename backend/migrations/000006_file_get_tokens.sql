-- +goose Up
CREATE TABLE file_get_tokens (
 token TEXT PRIMARY KEY,
 file_id TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
 expires_at INTEGER NOT NULL
);
-- +goose Down
DROP TABLE file_get_tokens;
