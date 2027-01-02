package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

func (r *Repository) GetTranscript(ctx context.Context, id string) (*model.Transcript, error) {
	t := &model.Transcript{TrackID: id, Segments: []model.TranscriptSegment{}}
	err := r.q.QueryRowContext(ctx, `SELECT audio_file_id, revision, created_at, updated_at FROM track_transcripts WHERE track_id = ?`, id).Scan(&t.AudioFileID, &t.Revision, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ResourceNotFound.New("Transcript not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get transcript: %w", err)
	}
	rows, err := r.q.QueryContext(ctx, `SELECT id, text, speaker, start_ms, end_ms FROM track_transcript_segments WHERE track_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("get transcript segments: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var segment model.TranscriptSegment
		if err := rows.Scan(&segment.ID, &segment.Text, &segment.Speaker, &segment.StartMs, &segment.EndMs); err != nil {
			return nil, fmt.Errorf("scan transcript segment: %w", err)
		}
		t.Segments = append(t.Segments, segment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transcript segments: %w", err)
	}
	return t, nil
}

func (r *Repository) SaveTranscript(ctx context.Context, t *model.Transcript) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO track_transcripts (track_id, audio_file_id, revision, created_at, updated_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT(track_id) DO UPDATE SET audio_file_id=excluded.audio_file_id, revision=excluded.revision, updated_at=excluded.updated_at`, t.TrackID, t.AudioFileID, t.Revision, t.CreatedAt, t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("save transcript: %w", err)
	}
	if _, err = r.q.ExecContext(ctx, `DELETE FROM track_transcript_segments WHERE track_id = ?`, t.TrackID); err != nil {
		return fmt.Errorf("delete transcript segments: %w", err)
	}
	for i, s := range t.Segments {
		if _, err = r.q.ExecContext(ctx, `INSERT INTO track_transcript_segments (track_id,id,position,text,speaker,start_ms,end_ms) VALUES (?,?,?,?,?,?,?)`, t.TrackID, s.ID, i, s.Text, s.Speaker, s.StartMs, s.EndMs); err != nil {
			return fmt.Errorf("save transcript segment: %w", err)
		}
	}
	return nil
}
