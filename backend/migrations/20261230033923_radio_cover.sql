-- +goose Up
ALTER TABLE radio_stations ADD COLUMN cover_file_id TEXT REFERENCES files(id);

-- +goose Down
ALTER TABLE radio_stations DROP COLUMN cover_file_id;
