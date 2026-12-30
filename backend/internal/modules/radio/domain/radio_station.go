package domain

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"golang.org/x/net/idna"
)

// RadioStation is a named live audio source saved by a user.
type RadioStation struct {
	id          string
	name        string
	streamURL   string
	createdAt   time.Time
	coverFileID *string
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
	if strings.HasPrefix(parsed.Host, "[") {
		// url.Parse can silently drop text that precedes a bracketed address.
		authority := value[len(parsed.Scheme)+len("://"):]
		if end := strings.IndexAny(authority, "/?#"); end >= 0 {
			authority = authority[:end]
		}
		if !strings.HasPrefix(authority[strings.LastIndex(authority, "@")+1:], "[") {
			return false
		}
	}
	return isStreamHost(parsed)
}

// hostIDNA maps internationalized host names the way browsers do, which is
// more lenient about underscores and hyphens than idna.Lookup.
var hostIDNA = idna.New(
	idna.MapForLookup(),
	idna.Transitional(false),
	idna.StrictDomainName(false),
	idna.CheckHyphens(false),
	idna.CheckJoiners(true),
	idna.BidiRule(),
)

// isStreamHost accepts an IP address or a host name, including single-label
// LAN names and internationalized names.
func isStreamHost(parsed *url.URL) bool {
	host := parsed.Hostname()
	if strings.HasPrefix(parsed.Host, "[") {
		addr, err := netip.ParseAddr(host)
		// Browsers do not support IPv6 zone identifiers.
		return err == nil && addr.Is6() && addr.Zone() == ""
	}

	if strings.ContainsFunc(host, func(r rune) bool { return r > unicode.MaxASCII }) {
		if !utf8.ValidString(host) {
			return false
		}
		var err error
		if host, err = hostIDNA.ToASCII(host); err != nil {
			return false
		}
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if label == "" || strings.ContainsFunc(label, isInvalidHostRune) {
			return false
		}
	}
	// Browsers read any host whose last label is numeric as an IPv4 address.
	if isNumericLabel(labels[len(labels)-1]) {
		addr, err := netip.ParseAddr(host)
		return err == nil && addr.Is4()
	}
	return true
}

func isInvalidHostRune(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_'
}

func isNumericLabel(label string) bool {
	digits := "0123456789"
	if hex, ok := strings.CutPrefix(label, "0x"); ok {
		label, digits = hex, "0123456789abcdef"
	}
	return strings.Trim(label, digits) == ""
}

// StoredRadioStation holds persisted radio station state.
type StoredRadioStation struct {
	ID          string
	Name        string
	StreamURL   string
	CreatedAt   time.Time
	CoverFileID *string
}

func RestoreRadioStation(stored StoredRadioStation) *RadioStation {
	return &RadioStation{id: stored.ID, name: stored.Name, streamURL: stored.StreamURL, createdAt: stored.CreatedAt, coverFileID: stored.CoverFileID}
}

func (s *RadioStation) ID() string           { return s.id }
func (s *RadioStation) Name() string         { return s.name }
func (s *RadioStation) StreamURL() string    { return s.streamURL }
func (s *RadioStation) CreatedAt() time.Time { return s.createdAt }

func (s *RadioStation) CoverFileID() *string      { return s.coverFileID }
func (s *RadioStation) SetCoverFileID(id *string) { s.coverFileID = id }
