package domain

import (
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// RadioStation is a named live audio source saved by a user.
type RadioStation struct {
	id        string
	name      string
	streamURL string
	createdAt time.Time
}

func NewRadioStation(name, streamURL string, now time.Time) (*RadioStation, error) {
	name, streamURL, err := normalizeDetails(name, streamURL)
	if err != nil {
		return nil, err
	}
	return &RadioStation{
		id:        uuid.NewString(),
		name:      name,
		streamURL: streamURL,
		createdAt: now.UTC(),
	}, nil
}

// Edit replaces the station's name and stream URL, applying the same rules as creation.
func (s *RadioStation) Edit(name, streamURL string) error {
	name, streamURL, err := normalizeDetails(name, streamURL)
	if err != nil {
		return err
	}
	s.name = name
	s.streamURL = streamURL
	return nil
}

// normalizeDetails trims and validates the details a user supplies.
func normalizeDetails(name, streamURL string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", apperr.InvalidInput.New("Name is required")
	}
	streamURL = strings.TrimSpace(streamURL)
	if !isStreamURL(streamURL) {
		return "", "", apperr.InvalidInput.New("Stream URL must be a valid HTTP or HTTPS URL")
	}
	return name, streamURL, nil
}

// isStreamURL checks only the format; the stream itself is never contacted.
func isStreamURL(value string) bool {
	if strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return false
	}
	if port := parsed.Port(); port != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return false
		}
	}
	return true
}

// StoredRadioStation holds persisted radio station state.
type StoredRadioStation struct {
	ID        string
	Name      string
	StreamURL string
	CreatedAt time.Time
}

func RestoreRadioStation(stored StoredRadioStation) *RadioStation {
	return &RadioStation{id: stored.ID, name: stored.Name, streamURL: stored.StreamURL, createdAt: stored.CreatedAt}
}

func (s *RadioStation) ID() string           { return s.id }
func (s *RadioStation) Name() string         { return s.name }
func (s *RadioStation) StreamURL() string    { return s.streamURL }
func (s *RadioStation) CreatedAt() time.Time { return s.createdAt }
