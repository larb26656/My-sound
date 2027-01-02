package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	playbacksqlite "github.com/larb26656/My-sound/backend/internal/modules/playback/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playback/model"
	"github.com/larb26656/My-sound/backend/internal/modules/playback/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type tracks struct {
	duration int
	err      error
}

func (t tracks) DurationSeconds(context.Context, string) (int, error) { return t.duration, t.err }

type failingRepo struct {
	*playbacksqlite.Repository
	err error
}

func (r failingRepo) Upsert(ctx context.Context, p *model.Progress) error {
	if err := r.Repository.Upsert(ctx, p); err != nil {
		return err
	}
	return r.err
}

func TestSaveProgressBoundariesAndRollback(t *testing.T) {
	pool := testkit.NewDatabase(t)
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES('track','Track','Artist','audio',180,'draft',1,1)`)
	require.NoError(t, err)
	repo := playbacksqlite.NewRepository(pool)
	svc := service.New(repo, tracks{duration: 180}, pool)
	ctx := context.Background()
	for _, position := range []int{0, 180} {
		before := time.Now().UTC()
		got, err := svc.SaveProgress(ctx, "track", position)
		require.NoError(t, err)
		require.Equal(t, position, got.PositionSeconds)
		require.False(t, got.UpdatedAt.Before(before))
	}
	for _, position := range []int{-1, 181} {
		_, err := svc.SaveProgress(ctx, "track", position)
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.InvalidInput.Code, failure.Code)
	}
	sentinel := errors.New("write failed")
	_, err = service.New(failingRepo{repo, sentinel}, tracks{duration: 180}, pool).SaveProgress(ctx, "track", 42)
	require.ErrorIs(t, err, sentinel)
	got, err := repo.Get(ctx, "track")
	require.NoError(t, err)
	require.Equal(t, 180, got.PositionSeconds)
	sentinel = errors.New("track lookup failed")
	_, err = service.New(repo, tracks{err: sentinel}, pool).SaveProgress(ctx, "track", 1)
	require.ErrorIs(t, err, sentinel)
	got, err = repo.Get(ctx, "track")
	require.NoError(t, err)
	require.Equal(t, 180, got.PositionSeconds)
}

type failedTransaction struct{ err error }

func (tx failedTransaction) WithinTransaction(context.Context, func(context.Context) error) error {
	return tx.err
}

func TestSaveProgressTransactionError(t *testing.T) {
	sentinel := errors.New("transaction failed")
	svc := service.New(nil, tracks{duration: 180}, failedTransaction{err: sentinel})
	got, err := svc.SaveProgress(context.Background(), "track", 1)
	require.Nil(t, got)
	require.ErrorIs(t, err, sentinel)
}

func TestSaveProgressKeepsLatestThree(t *testing.T) {
	pool := testkit.NewDatabase(t)
	for _, id := range []string{"first", "second", "third", "fourth"} {
		_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,180,'draft',1,1)`, id, id, id)
		require.NoError(t, err)
	}
	repo := playbacksqlite.NewRepository(pool)
	svc := service.New(repo, tracks{duration: 180}, pool)
	ctx := context.Background()
	for i, id := range []string{"first", "second", "third", "fourth"} {
		_, err := svc.SaveProgress(ctx, id, 10+i)
		require.NoError(t, err)
	}

	_, err := repo.Get(ctx, "first")
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	for _, id := range []string{"second", "third", "fourth"} {
		got, err := repo.Get(ctx, id)
		require.NoError(t, err)
		require.Equal(t, id, got.TrackID)
	}
	latest, err := svc.GetLatestProgress(ctx)
	require.NoError(t, err)
	require.Equal(t, "fourth", latest.TrackID)
}

func TestGetLatestProgress(t *testing.T) {
	pool := testkit.NewDatabase(t)
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES('track','Track','Artist','audio',180,'draft',1,1)`)
	require.NoError(t, err)
	repo := playbacksqlite.NewRepository(pool)
	svc := service.New(repo, tracks{duration: 180}, pool)
	ctx := context.Background()
	_, err = svc.SaveProgress(ctx, "track", 42)
	require.NoError(t, err)

	got, err := svc.GetLatestProgress(ctx)

	require.NoError(t, err)
	require.Equal(t, "track", got.TrackID)
	require.Equal(t, 42, got.PositionSeconds)
}

func TestDeleteProgress(t *testing.T) {
	pool := testkit.NewDatabase(t)
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES('track','Track','Artist','audio',180,'draft',1,1)`)
	require.NoError(t, err)
	repo := playbacksqlite.NewRepository(pool)
	svc := service.New(repo, tracks{duration: 180}, pool)
	ctx := context.Background()
	_, err = svc.SaveProgress(ctx, "track", 42)
	require.NoError(t, err)

	require.NoError(t, svc.DeleteProgress(ctx, "track"))
	_, err = repo.Get(ctx, "track")
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)

	svc = service.New(repo, tracks{err: apperr.ResourceNotFound.New("Track not found")}, pool)
	err = svc.DeleteProgress(ctx, "missing")
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
}
