package api

import "context"

// Tracks exposes track information needed by other modules.
type Tracks interface {
	DurationSeconds(ctx context.Context, id string) (int, error)
}
