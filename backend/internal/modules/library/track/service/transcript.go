package service

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

var (
	audioRequired      = apperr.Definition{Kind: apperr.KindConflict, Code: "TRACK_AUDIO_REQUIRED"}
	transcriptConflict = apperr.Definition{Kind: apperr.KindConflict, Code: "TRANSCRIPT_REVISION_CONFLICT"}
	audioChanged       = apperr.Definition{Kind: apperr.KindConflict, Code: "TRANSCRIPT_AUDIO_CHANGED"}
)

type TranscriptInput struct {
	Revision int
	Rebind   bool
	Segments []model.TranscriptSegment
}

func validateTranscript(input TranscriptInput) error {
	if input.Revision < 0 || input.Segments == nil {
		return apperr.InvalidInput.New("Revision and segments are required")
	}
	ids := map[string]bool{}
	var previous *model.TranscriptSegment
	for i := range input.Segments {
		s := &input.Segments[i]
		if strings.TrimSpace(s.ID) == "" || strings.TrimSpace(s.Text) == "" || ids[s.ID] {
			return apperr.InvalidInput.New("Segment IDs must be unique and text must not be blank")
		}
		ids[s.ID] = true
		if s.EndMs != nil && (s.StartMs == nil || *s.EndMs <= *s.StartMs) {
			return apperr.InvalidInput.New("Segment end must follow its start")
		}
		if s.StartMs != nil {
			if *s.StartMs < 0 || (previous != nil && (*s.StartMs <= *previous.StartMs || (previous.EndMs != nil && *previous.EndMs > *s.StartMs))) {
				return apperr.InvalidInput.New("Segment times must be ordered and non-overlapping")
			}
			previous = s
		}
	}
	return nil
}

func (s *Service) GetTranscript(ctx context.Context, id string) (*model.Transcript, error) {
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	t, err := s.repo.GetTranscript(ctx, id)
	if err != nil {
		return nil, err
	}
	t.AudioBindingCurrent = track.AudioFileID != nil && *track.AudioFileID == t.AudioFileID
	return t, nil
}

func (s *Service) PutTranscript(ctx context.Context, id string, input TranscriptInput) (*model.Transcript, bool, error) {
	if err := validateTranscript(input); err != nil {
		return nil, false, err
	}
	var result *model.Transcript
	created := false
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		track, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if track.AudioFileID == nil {
			return audioRequired.New("Upload and attach an audio file to the Track before saving its transcript.")
		}
		existing, err := s.repo.GetTranscript(ctx, id)
		if err != nil {
			var app *apperr.AppError
			if !errors.As(err, &app) || app.Kind != apperr.KindNotFound {
				return err
			}
			existing = nil
		}
		now := s.now().UTC().UnixNano()
		if existing == nil {
			if input.Revision != 0 {
				return transcriptConflict.New("Transcript revision does not match")
			}
			created = true
			result = &model.Transcript{TrackID: id, AudioFileID: *track.AudioFileID, Revision: 1, CreatedAt: now, UpdatedAt: now, Segments: input.Segments, AudioBindingCurrent: true}
		} else {
			current := existing.AudioFileID == *track.AudioFileID
			if current && reflect.DeepEqual(existing.Segments, input.Segments) {
				existing.AudioBindingCurrent = true
				result = existing
				return nil
			}
			if !current && !input.Rebind {
				return audioChanged.New("Transcript audio has changed and requires review")
			}
			if input.Revision != existing.Revision {
				return transcriptConflict.New("Transcript revision does not match")
			}
			existing.AudioFileID = *track.AudioFileID
			existing.Revision++
			existing.UpdatedAt = now
			existing.Segments = input.Segments
			existing.AudioBindingCurrent = true
			result = existing
		}
		return s.repo.SaveTranscript(ctx, result)
	})
	return result, created, err
}
