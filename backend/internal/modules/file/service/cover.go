package service

import (
	"bytes"
	"context"
	"io"

	"golang.org/x/image/webp"
)

// ValidateCover verifies the complete WebP image and its permitted dimensions.
func ValidateCover(ctx context.Context, input io.Reader) (string, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	config, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Width != config.Height || config.Width > 1024 {
		return "", ErrInvalidContent
	}
	if _, err := webp.Decode(bytes.NewReader(data)); err != nil {
		return "", ErrInvalidContent
	}
	return "image/webp", nil
}
