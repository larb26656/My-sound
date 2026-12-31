package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestGetByID(t *testing.T) {
	t.Run("ReturnsCreatedTrack", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		now := time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC)
		cover := "cover"
		track := newTestTrack("original", "artist", &cover, "audio", 42, now)
		require.NoError(t, repo.Create(ctx, track))

		// Act
		got, err := repo.GetByID(ctx, track.ID)

		// Assert
		require.NoError(t, err)
		require.Equal(t, track, got)
	})
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := newTestTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID))

		// Act
		_, err := repo.GetByID(ctx, track.ID)

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestUpdateMetadata(t *testing.T) {
	t.Run("PreservesStateUpdatedSeparately", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		db := testkit.NewDatabase(t)
		repo := NewRepository(db)
		now := time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC)
		cover := "cover"
		track := newTestTrack("original", "artist", &cover, "audio", 42, now)
		require.NoError(t, repo.Create(ctx, track))
		_, err := db.ExecContext(ctx, `INSERT INTO files (id, bucket, object_key, original_name, allowed_media_types, byte_limit, created_at, confirmation_deadline) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, "file-1", "track-audio", "one", "one.wav", "[]", 100, 1, 2)
		require.NoError(t, err)
		metadataTrack, err := repo.GetByID(ctx, track.ID)
		require.NoError(t, err)
		stateTrack, err := repo.GetByID(ctx, track.ID)
		require.NoError(t, err)

		// Act
		fileID := "file-1"
		stateTrack.AudioFileID, stateTrack.DurationSeconds, stateTrack.State, stateTrack.UpdatedAt = &fileID, 17, domain.Ready, now
		require.NoError(t, repo.UpdateState(ctx, stateTrack))
		metadataTrack.Title, metadataTrack.Artist, metadataTrack.UpdatedAt = "updated", "new artist", now.Add(time.Hour)
		require.NoError(t, repo.UpdateMetadata(ctx, metadataTrack))
		got, err := repo.GetByID(ctx, track.ID)

		// Assert
		require.NoError(t, err)
		require.Equal(t, domain.Ready, got.State)
		require.Equal(t, "updated", got.Title)
		require.Equal(t, "new artist", got.Artist)
		require.Equal(t, now.Add(time.Hour), got.UpdatedAt)
		require.Equal(t, &cover, got.CoverKey)
		require.Equal(t, "audio", got.AudioKey)
		require.Equal(t, 17, got.DurationSeconds)
	})
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := newTestTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID))

		// Act
		err := repo.UpdateMetadata(ctx, track)

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestUpdateState(t *testing.T) {
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := newTestTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID))

		// Act
		err := repo.UpdateState(ctx, track)

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestDelete(t *testing.T) {
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := newTestTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID))

		// Act
		err := repo.Delete(ctx, track.ID)

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestListTracksWithTiedCreationTimes(t *testing.T) {
	// Arrange
	ctx := context.Background()
	repo := NewRepository(testkit.NewDatabase(t))
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"c", "a", "b"} {
		track := &domain.Track{ID: id, Title: "title", Artist: "artist", AudioKey: "audio", DurationSeconds: 1, State: domain.Draft, CreatedAt: now, UpdatedAt: now}
		require.NoError(t, repo.Create(ctx, track))
	}
	// Act
	first, err := repo.List(ctx, nil, 1)
	require.NoError(t, err)
	second, err := repo.List(ctx, &repository.TrackListCursor{CreatedAt: now.UnixNano(), ID: first[0].ID}, 2)
	// Assert
	require.NoError(t, err)
	require.Equal(t, "a", first[0].ID)
	require.Equal(t, []string{"b", "c"}, []string{second[0].ID, second[1].ID})
}

func newTestTrack(title, artist string, cover *string, audio string, duration int, now time.Time) *domain.Track {
	return &domain.Track{ID: uuid.NewString(), Title: title, Artist: artist, CoverKey: cover, AudioKey: audio, DurationSeconds: duration, State: domain.Draft, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
}

func TestRejectInvalidPersistedTrack(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		audio       *string
		duration    int
	}{
		{name: "negative duration", state: "draft", duration: -1},
		{name: "ready without audio", state: "ready", duration: 1},
		{name: "draft with audio", state: "draft", audio: ptr("file"), duration: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testkit.NewDatabase(t)
			_, err := db.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES('file','private','file','file','[]',100,1,2)`)
			require.NoError(t, err)
			_, err = db.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES('id','title','artist','audio',?,?,1,1,?)`, tc.duration, tc.state, tc.audio)
			require.NoError(t, err)
			_, err = NewRepository(db).GetByID(context.Background(), "id")
			require.ErrorContains(t, err, "restore track")
		})
	}
}
func ptr(value string) *string { return &value }

func TestScanRejectsInvalidState(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		state    domain.State
		audio    *string
		duration int
	}{
		{name: "blank ID", id: " ", state: domain.Draft},
		{name: "unknown state", id: "id", state: "unknown"},
		{name: "ready with blank audio ID", id: "id", state: domain.Ready, audio: ptr(" ")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scanned := TrackScan{Stored: domain.Track{ID: tc.id}, State: tc.state, Duration: tc.duration}
			if tc.audio != nil {
				scanned.AudioFile.Valid = true
				scanned.AudioFile.String = *tc.audio
			}
			_, err := scanned.RestoreTrack()
			require.ErrorContains(t, err, "restore track")
		})
	}
}
