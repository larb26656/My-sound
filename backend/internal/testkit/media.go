package testkit

import (
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/require"
)

// CoverWebP is a 2x2 square WebP used by cover upload tests.
const CoverWebP = "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="

// NonSquareWebP is a WebP that cover validation rejects.
const NonSquareWebP = "UklGRhwAAABXRUJQVlA4TBAAAAAvA0AAAAdQv6hf/wMR0f8A"

// CoverWebPBytes decodes CoverWebP.
func CoverWebPBytes(t testing.TB) []byte {
	t.Helper()
	image, err := base64.StdEncoding.DecodeString(CoverWebP)
	require.NoError(t, err)
	return image
}

// ValidWAV returns a one-second mono WAV used by audio upload tests.
func ValidWAV() []byte {
	wav := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	wav = append(wav, make([]byte, 88200)...)
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(wav)-44))
	return wav
}

// EmptyWAV returns a WAV header with no audio samples.
func EmptyWAV() []byte {
	return []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
}
