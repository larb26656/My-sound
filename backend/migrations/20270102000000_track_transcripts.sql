-- +goose Up
CREATE TABLE track_transcripts (
    track_id TEXT PRIMARY KEY NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    audio_file_id TEXT NOT NULL,
    revision INTEGER NOT NULL CHECK (revision >= 1),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
CREATE TABLE track_transcript_segments (
    track_id TEXT NOT NULL REFERENCES track_transcripts(track_id) ON DELETE CASCADE,
    id TEXT NOT NULL,
    position INTEGER NOT NULL CHECK (position >= 0),
    text TEXT NOT NULL,
    start_ms INTEGER CHECK (start_ms IS NULL OR start_ms >= 0),
    end_ms INTEGER CHECK (end_ms IS NULL OR (start_ms IS NOT NULL AND end_ms > start_ms)),
    speaker TEXT,
    PRIMARY KEY (track_id, id),
    UNIQUE (track_id, position)
);
-- +goose Down
DROP TABLE track_transcript_segments;
DROP TABLE track_transcripts;
