-- +goose Up
CREATE TABLE files (
 id TEXT PRIMARY KEY,
 bucket TEXT NOT NULL,
 object_key TEXT NOT NULL,
 original_name TEXT NOT NULL,
 allowed_media_types TEXT NOT NULL,
 validator_id TEXT NOT NULL DEFAULT '',
 byte_limit INTEGER NOT NULL,
 state TEXT NOT NULL DEFAULT 'pending',
 created_at INTEGER NOT NULL,
 confirmation_deadline INTEGER NOT NULL,
 verified_media_type TEXT NOT NULL DEFAULT '',
 actual_size INTEGER NOT NULL DEFAULT 0,
 rejection_reason TEXT NOT NULL DEFAULT '',
 UNIQUE(bucket, object_key)
);
CREATE TABLE file_put_tokens (
 token TEXT PRIMARY KEY,
 file_id TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
 expires_at INTEGER NOT NULL
);
-- +goose Down
DROP TABLE file_put_tokens;
DROP TABLE files;
