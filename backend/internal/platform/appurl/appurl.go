// Package appurl validates the application-wide APP_URL setting.
package appurl

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// Parse validates APP_URL. An empty value is the local development default and
// leaves generated media URLs origin-relative. A configured value must be an
// absolute http or https URL; a path prefix is kept so reverse proxies can
// mount the app under a base path.
func Parse(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("APP_URL is invalid: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("APP_URL must be an absolute http or https URL")
	}
	if parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("APP_URL must be an absolute http or https URL")
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(parsed.Path, "/"))
	if parsed.Path != "" && parsed.Path != "/" && cleaned != strings.TrimSuffix(parsed.Path, "/") {
		return "", fmt.Errorf("APP_URL path must not contain empty, current, or parent segments")
	}
	parsed.Path = strings.TrimSuffix(cleaned, "/")
	if parsed.Path == "/" {
		parsed.Path = ""
	}
	parsed.RawPath = ""
	return strings.TrimSuffix(parsed.String(), "/"), nil
}
