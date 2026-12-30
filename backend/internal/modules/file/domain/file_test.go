package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func validInput() NewFileInput {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return NewFileInput{Bucket: "audio", ObjectKey: "tracks/song.mp3", OriginalName: "song.mp3", AllowedMediaTypes: []string{"audio/mpeg"}, ByteLimit: 100, CreatedAt: now, ConfirmationDeadline: now.Add(time.Hour)}
}

func TestNewFile(t *testing.T) {
	t.Run("should create a pending file and protect its upload rule", func(t *testing.T) {
		input := validInput()
		file, err := NewFile(input)
		require.NoError(t, err)
		require.NotEmpty(t, file.ID())
		require.Equal(t, Pending, file.State())
		require.Equal(t, input.ObjectKey, file.ObjectKey())
		input.AllowedMediaTypes[0] = "changed"
		file.AllowedMediaTypes()[0] = "changed again"
		require.Equal(t, []string{"audio/mpeg"}, file.AllowedMediaTypes())
	})
	t.Run("should reject invalid upload details", func(t *testing.T) {
		cases := []func(*NewFileInput){
			func(i *NewFileInput) { i.Bucket = "" },
			func(i *NewFileInput) { i.ObjectKey = "a/../b" },
			func(i *NewFileInput) { i.ObjectKey = `a\b` },
			func(i *NewFileInput) { i.OriginalName = " " },
			func(i *NewFileInput) { i.AllowedMediaTypes = nil },
			func(i *NewFileInput) { i.ByteLimit = 0 },
			func(i *NewFileInput) { i.ConfirmationDeadline = i.CreatedAt },
		}
		for _, mutate := range cases {
			input := validInput()
			mutate(&input)
			_, err := NewFile(input)
			require.Error(t, err)
		}
	})
}

func TestFileMarkReady(t *testing.T) {
	t.Run("should record verified content", func(t *testing.T) {
		file, err := NewFile(validInput())
		require.NoError(t, err)
		require.NoError(t, file.MarkReady("audio/mpeg", 80))
		require.Equal(t, Ready, file.State())
		require.Equal(t, "audio/mpeg", file.VerifiedMediaType())
		require.EqualValues(t, 80, file.ActualSize())
		require.Error(t, file.Reject("invalid"))
	})
	t.Run("should preserve pending state for invalid content details", func(t *testing.T) {
		file, err := NewFile(validInput())
		require.NoError(t, err)
		for _, tc := range []struct {
			mediaType string
			size      int64
		}{{"image/png", 1}, {"audio/mpeg", -1}, {"audio/mpeg", 101}} {
			require.Error(t, file.MarkReady(tc.mediaType, tc.size))
			require.Equal(t, Pending, file.State())
		}
	})
}

func TestFileAssignVerifiedObjectKey(t *testing.T) {
	t.Run("should record the verified key while the file is pending", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)

		// Act
		err = file.AssignVerifiedObjectKey("tracks/song.mp3")

		// Assert
		require.NoError(t, err)
		require.Equal(t, "tracks/song.mp3", file.ObjectKey())
		require.Equal(t, Pending, file.State())
	})
	t.Run("should reject an unsafe key", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)

		// Act
		err = file.AssignVerifiedObjectKey("a/../b")

		// Assert
		require.Error(t, err)
		require.Equal(t, "tracks/song.mp3", file.ObjectKey())
	})
	t.Run("should reject a non-pending file", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)
		require.NoError(t, file.MarkReady("audio/mpeg", 80))

		// Act
		err = file.AssignVerifiedObjectKey("tracks/other.mp3")

		// Assert
		require.Error(t, err)
		require.Equal(t, "tracks/song.mp3", file.ObjectKey())
	})
}

func TestFileRelocate(t *testing.T) {
	t.Run("should move a ready file to another bucket and key", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)
		require.NoError(t, file.MarkReady("audio/mpeg", 80))

		// Act
		err = file.Relocate("private", "tracks/song.mp3")

		// Assert
		require.NoError(t, err)
		require.Equal(t, "private", file.Bucket())
		require.Equal(t, "tracks/song.mp3", file.ObjectKey())
		require.Equal(t, Ready, file.State())
	})
	t.Run("should move a pending file to another bucket and key", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)

		// Act
		err = file.Relocate("public", "tracks/song")

		// Assert
		require.NoError(t, err)
		require.Equal(t, "public", file.Bucket())
		require.Equal(t, "tracks/song", file.ObjectKey())
		require.Equal(t, Pending, file.State())
	})
	t.Run("should reject an unsafe location", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)

		// Act
		err = file.Relocate("private", "a/../b")

		// Assert
		require.Error(t, err)
		require.Equal(t, "audio", file.Bucket())
		require.Equal(t, "tracks/song.mp3", file.ObjectKey())
	})
	t.Run("should reject a file with an unknown state", func(t *testing.T) {
		// Arrange
		file, err := NewFile(validInput())
		require.NoError(t, err)
		file.state = State("unknown")

		// Act
		err = file.Relocate("private", "tracks/song.mp3")

		// Assert
		require.Error(t, err)
		require.Equal(t, "audio", file.Bucket())
		require.Equal(t, "tracks/song.mp3", file.ObjectKey())
	})
}

func TestFileReject(t *testing.T) {
	t.Run("should record a reason and prevent later verification", func(t *testing.T) {
		file, err := NewFile(validInput())
		require.NoError(t, err)
		require.Error(t, file.Reject(" "))
		require.NoError(t, file.Reject("unsupported content"))
		require.Equal(t, Rejected, file.State())
		require.Equal(t, "unsupported content", file.RejectionReason())
		require.Error(t, file.MarkReady("audio/mpeg", 10))
		require.Error(t, file.Reject("again"))
	})
}
