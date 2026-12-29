-- +goose Up
ALTER TABLE tracks ADD COLUMN cover_file_id TEXT REFERENCES files(id);
ALTER TABLE playlists ADD COLUMN cover_file_id TEXT REFERENCES files(id);

-- +goose Down
ALTER TABLE playlists DROP COLUMN cover_file_id;
ALTER TABLE tracks DROP COLUMN cover_file_id;
