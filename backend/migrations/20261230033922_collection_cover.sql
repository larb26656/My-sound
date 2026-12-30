-- +goose Up
ALTER TABLE collections ADD COLUMN cover_file_id TEXT REFERENCES files(id);

-- +goose Down
ALTER TABLE collections DROP COLUMN cover_file_id;
