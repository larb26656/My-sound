-- +goose Up
CREATE TABLE radio_stations (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    stream_url TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE radio_stations;
