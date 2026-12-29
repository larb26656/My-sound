package cursor

import (
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// Position validates the endpoint-specific fields in a cursor.
type Position interface {
	ValidateCursor() error
}

type payload[P Position] struct {
	Version  int `json:"version"`
	Position *P  `json:"position"`
}

// Paginate fetches one extra item to determine whether a continuation exists.
// The fetch function must apply the position using the same ordering as positionOf.
func Paginate[T any, P Position](token string, pageSize int, fetch func(*P, int) ([]T, error), positionOf func(T) P) ([]T, string, error) {
	if pageSize < 1 || pageSize > 100 {
		return nil, "", apperr.InvalidInput.New("Invalid page size")
	}
	var position *P
	if token != "" {
		var decoded payload[P]
		if err := Decode(token, &decoded); err != nil || decoded.Version != 1 || decoded.Position == nil {
			return nil, "", apperr.InvalidInput.New("Invalid cursor")
		}
		if err := (*decoded.Position).ValidateCursor(); err != nil {
			return nil, "", apperr.InvalidInput.New("Invalid cursor")
		}
		position = decoded.Position
	}
	items, err := fetch(position, pageSize+1)
	if err != nil {
		return nil, "", fmt.Errorf("fetch cursor page: %w", err)
	}
	if len(items) <= pageSize {
		return items, "", nil
	}
	items = items[:pageSize]
	nextPosition := positionOf(items[len(items)-1])
	next, err := Encode(payload[P]{Version: 1, Position: &nextPosition})
	if err != nil {
		return nil, "", fmt.Errorf("encode cursor: %w", err)
	}
	return items, next, nil
}
