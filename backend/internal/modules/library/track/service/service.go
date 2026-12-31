package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	libraryrepo "github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/database"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
)

// Service coordinates track operations.
type Service struct {
	repo  repository.Repository
	now   func() time.Time
	files fileapi.Files
	tx    database.Transactor

	views libraryrepo.TrackViews
}

func New(repo repository.Repository, views libraryrepo.TrackViews) *Service {
	return &Service{repo: repo, views: views, now: time.Now}
}

func (s *Service) Create(ctx context.Context, input CreateTrackInput) (*domain.Track, error) {
	if err := validateMetadata(input.Title, input.Artist); err != nil {
		return nil, err
	}

	if input.DurationSeconds < 0 {
		return nil, apperr.InvalidInput.New("Duration must not be negative")
	}
	now := s.now().UTC()
	track := &domain.Track{ID: uuid.NewString(), Title: input.Title, Artist: input.Artist, CoverKey: cloneString(input.CoverKey), AudioKey: input.AudioKey, DurationSeconds: input.DurationSeconds, State: domain.Draft, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Create(ctx, track); err != nil {
		return nil, fmt.Errorf("create track: %w", err)
	}
	return track, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Track, error) {
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	return track, nil
}

func (s *Service) EditMetadata(ctx context.Context, id string, input EditMetadataInput) (*domain.Track, error) {
	if err := validateMetadata(input.Title, input.Artist); err != nil {
		return nil, err
	}
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load track for metadata edit: %w", err)
	}
	track.Title, track.Artist, track.UpdatedAt = input.Title, input.Artist, s.now().UTC()
	if err := s.repo.UpdateMetadata(ctx, track); err != nil {
		return nil, fmt.Errorf("save track metadata: %w", err)
	}
	return track, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if s.tx != nil && s.files != nil {
		return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
			track, err := s.repo.GetByID(ctx, id)
			if err != nil {
				return err
			}
			if err := s.repo.Delete(ctx, id); err != nil {
				return err
			}
			if track.CoverFileID != nil {
				return s.files.MarkDeleted(ctx, *track.CoverFileID)
			}
			return nil
		})
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete track: %w", err)
	}
	return nil
}

func validateMetadata(title, artist string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(artist) == "" {
		return apperr.InvalidInput.New("Title and artist are required")
	}
	return nil
}

// WithFiles enables the audio upload workflow.
func (s *Service) WithFiles(files fileapi.Files, tx database.Transactor) *Service {
	s.files, s.tx = files, tx
	return s
}

const audioBucket = "private"

func (s *Service) StartAudioUpload(ctx context.Context, id, name string) (fileapi.Upload, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return fileapi.Upload{}, err
	}
	return s.files.StartUpload(ctx, fileapi.StartUploadInput{Bucket: audioBucket, ObjectKey: "tracks/" + id + "/audio/" + uuid.NewString(), OriginalName: name, AllowedMediaTypes: []string{"audio/mpeg", "audio/wav", "audio/x-wav", "audio/flac", "audio/ogg", "audio/mp4"}})
}

// GetAudioURL returns a temporary read URL for the track's ready audio.
func (s *Service) GetAudioURL(ctx context.Context, id string) (fileapi.ReadURL, error) {
	track, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fileapi.ReadURL{}, fmt.Errorf("load track for audio: %w", err)
	}
	if track.State != domain.Ready || track.AudioFileID == nil {
		return fileapi.ReadURL{}, apperr.ResourceNotFound.New("Track audio not found")
	}
	read, err := s.files.GetReadURL(ctx, fileapi.GetReadURLInput{FileID: *track.AudioFileID})
	if err != nil {
		return fileapi.ReadURL{}, fmt.Errorf("get track audio URL: %w", err)
	}
	return read, nil
}

func (s *Service) ConfirmAudioUpload(ctx context.Context, id, fileID string) (*domain.Track, error) {
	return confirmed(s.confirmAudioUpload(ctx, id, fileID))
}

// confirmAudioUpload returns a rejection reason separately so that an enclosing
// transaction can commit the rejection.
func (s *Service) confirmAudioUpload(ctx context.Context, id, fileID string) (*domain.Track, string, error) {
	var track *domain.Track
	var rejection string
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		track, err = s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		loc, err := s.files.GetLocation(ctx, fileID)
		if err != nil {
			return err
		}
		prefix := "tracks/" + id + "/audio/"
		if loc.Bucket != audioBucket || !strings.HasPrefix(loc.ObjectKey, prefix) || strings.Contains(strings.TrimPrefix(loc.ObjectKey, prefix), "/") {
			return apperr.InvalidInput.New("File does not belong to track")
		}
		result, err := s.files.Confirm(ctx, fileID)
		if err != nil {
			return err
		}
		if result.RejectionReason != "" {
			rejection = result.RejectionReason
			return nil
		}
		stream, err := s.files.Open(ctx, fileID)
		if err != nil {
			return fmt.Errorf("open confirmed audio: %w", err)
		}
		duration, probeErr := audioDuration(ctx, stream)
		closeErr := stream.Close()
		if probeErr != nil {
			return probeErr
		}
		if closeErr != nil {
			return fmt.Errorf("close audio: %w", closeErr)
		}
		if strings.TrimSpace(fileID) == "" || duration < 0 {
			return fmt.Errorf("invalid audio details")
		}
		track.AudioFileID, track.DurationSeconds, track.State, track.UpdatedAt = &fileID, duration, domain.Ready, s.now().UTC()
		return s.repo.UpdateState(ctx, track)
	})
	if err != nil {
		return nil, "", fmt.Errorf("confirm track audio: %w", err)
	}
	return track, rejection, nil
}

// List returns tracks newest first, using ID to break creation-time ties.
func (s *Service) List(ctx context.Context, token string, pageSize int) ([]*domain.Track, string, error) {
	return cursor.Paginate(token, pageSize,
		func(position *repository.TrackListCursor, limit int) ([]*domain.Track, error) {
			return s.repo.List(ctx, position, limit)
		},
		func(track *domain.Track) repository.TrackListCursor {
			return repository.TrackListCursor{CreatedAt: track.CreatedAt.UnixNano(), ID: track.ID}
		},
	)
}

// confirmed reports a committed File rejection as invalid input.
func confirmed(track *domain.Track, rejection string, err error) (*domain.Track, error) {
	if err != nil {
		return nil, err
	}
	if rejection != "" {
		return nil, apperr.InvalidInput.New(rejection)
	}
	return track, nil
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}
