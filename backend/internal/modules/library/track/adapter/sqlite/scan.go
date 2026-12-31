package sqlite

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
)

const trackColumns = `id, title, artist, cover_key, audio_key, duration_seconds, state, created_at, updated_at, audio_file_id, cover_file_id`

type rowScanner interface{ Scan(dest ...any) error }

// TrackScan holds the nullable Track columns read from SQLite.
type TrackScan struct {
	Stored    domain.Track
	State     domain.State
	Cover     sql.NullString
	AudioFile sql.NullString
	CoverFile sql.NullString
	CreatedAt int64
	UpdatedAt int64
	Duration  int
}

// Dest returns Scan destinations for trackColumns, in order.
func (s *TrackScan) Dest() []any {
	return []any{
		&s.Stored.ID, &s.Stored.Title, &s.Stored.Artist, &s.Cover, &s.Stored.AudioKey,
		&s.Duration, &s.State, &s.CreatedAt, &s.UpdatedAt, &s.AudioFile, &s.CoverFile,
	}
}

// RestoreTrack rebuilds a Track from scanned SQLite columns.
func (s *TrackScan) RestoreTrack() (*domain.Track, error) {
	if s.AudioFile.Valid {
		fileID := s.AudioFile.String
		s.Stored.AudioFileID = &fileID
	}
	s.Stored.State, s.Stored.DurationSeconds = s.State, s.Duration
	if s.Cover.Valid {
		cover := s.Cover.String
		s.Stored.CoverKey = &cover
	}
	if s.CoverFile.Valid {
		coverFile := s.CoverFile.String
		s.Stored.CoverFileID = &coverFile
	}
	s.Stored.CreatedAt = time.Unix(0, s.CreatedAt).UTC()
	s.Stored.UpdatedAt = time.Unix(0, s.UpdatedAt).UTC()
	t := s.Stored
	if strings.TrimSpace(t.ID) == "" {
		return nil, fmt.Errorf("restore track: invalid track ID")
	}
	if t.DurationSeconds < 0 {
		return nil, fmt.Errorf("restore track: invalid track duration")
	}
	switch t.State {
	case domain.Draft:
		if t.AudioFileID != nil {
			return nil, fmt.Errorf("restore track: draft track has an audio file")
		}
	case domain.Ready:
		if t.AudioFileID == nil || strings.TrimSpace(*t.AudioFileID) == "" {
			return nil, fmt.Errorf("restore track: ready track has no audio file")
		}
	default:
		return nil, fmt.Errorf("restore track: invalid track state %q", t.State)
	}
	return &t, nil
}

func scanTrack(row rowScanner) (*domain.Track, error) {
	var scanned TrackScan
	if err := row.Scan(scanned.Dest()...); err != nil {
		return nil, err
	}
	return scanned.RestoreTrack()
}
