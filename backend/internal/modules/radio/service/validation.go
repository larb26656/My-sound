package service

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"golang.org/x/net/idna"
)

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
