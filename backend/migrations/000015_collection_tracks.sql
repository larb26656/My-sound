-- +goose Up
-- track_id is the primary key, so a Track belongs to at most one Collection.
CREATE TABLE collection_tracks (
    track_id TEXT PRIMARY KEY NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position >= 0),
    added_at INTEGER NOT NULL
);
CREATE INDEX idx_collection_tracks_order ON collection_tracks (collection_id, position, track_id);

-- +goose Down
DROP TABLE collection_tracks;
