-- +goose Up
CREATE TABLE playback_progress (
    track_id TEXT PRIMARY KEY NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    position_seconds INTEGER NOT NULL CHECK (position_seconds >= 0),
    updated_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE playback_progress;
