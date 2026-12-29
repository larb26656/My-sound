package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateCover(t *testing.T) {
	square, err := base64.StdEncoding.DecodeString("UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA=")
	require.NoError(t, err)
	rectangle, err := base64.StdEncoding.DecodeString("UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAEAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA=")
	require.NoError(t, err)
	t.Run("should accept a valid square WebP", func(t *testing.T) {
		mediaType, err := ValidateCover(context.Background(), bytes.NewReader(square))
		require.NoError(t, err)
		require.Equal(t, "image/webp", mediaType)
	})
	t.Run("should reject invalid images", func(t *testing.T) {
		for _, data := range [][]byte{rectangle, square[:len(square)-10], []byte("not an image")} {
			_, err := ValidateCover(context.Background(), bytes.NewReader(data))
			require.ErrorIs(t, err, ErrInvalidContent)
		}
	})
}
