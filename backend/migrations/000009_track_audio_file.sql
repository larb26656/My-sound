-- +goose Up
ALTER TABLE tracks ADD COLUMN audio_file_id TEXT REFERENCES files(id);
-- Existing audio keys were never verified by the File module.
UPDATE tracks SET state = 'draft' WHERE state = 'ready';

-- +goose Down
ALTER TABLE tracks DROP COLUMN audio_file_id;
