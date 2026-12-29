-- +goose Up
CREATE TABLE tracks (
    id TEXT PRIMARY KEY NOT NULL,
    title TEXT NOT NULL,
    artist TEXT NOT NULL,
    cover_key TEXT,
    audio_key TEXT NOT NULL,
    duration_seconds INTEGER NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('draft', 'ready')),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE tracks;
