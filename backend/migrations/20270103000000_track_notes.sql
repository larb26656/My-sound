-- +goose Up
CREATE TABLE track_notes (
    track_id TEXT PRIMARY KEY NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    content TEXT NOT NULL
);
-- +goose Down
DROP TABLE track_notes;
