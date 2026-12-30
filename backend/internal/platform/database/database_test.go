package database

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

func TestNewPoolPersistsDataAndEnablesForeignKeys(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "nested", "my-sound.db")

	db, err := NewPool(ctx, path)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `CREATE TABLE parent (id INTEGER PRIMARY KEY); CREATE TABLE child (parent_id INTEGER REFERENCES parent(id))`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO child(parent_id) VALUES (1)`)
	require.Error(t, err, "foreign keys must be enforced by the production DSN")
	_, err = db.ExecContext(ctx, `INSERT INTO parent(id) VALUES (1)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO child(parent_id) VALUES (1)`)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	db, err = NewPool(ctx, path)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM child`).Scan(&count))
	require.Equal(t, 1, count)
}

func TestWithinTransactionCommitsAndRollsBack(t *testing.T) {
	// Arrange
	ctx := context.Background()
	db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	_, err = db.ExecContext(ctx, `CREATE TABLE values_table (value INTEGER)`)
	require.NoError(t, err)

	require.NoError(t, db.WithinTransaction(ctx, func(ctx context.Context) error {
		_, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (1)`)
		return err
	}))

	rollback := db.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (2)`); err != nil {
			return err
		}
		return context.Canceled
	})
	require.ErrorIs(t, rollback, context.Canceled)

	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM values_table`).Scan(&count))
	require.Equal(t, 1, count)
}

func TestWithinTransactionJoinsOuterAndDefersCommit(t *testing.T) {
	// Arrange
	ctx := context.Background()
	db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	_, err = db.ExecContext(ctx, `CREATE TABLE values_table (value INTEGER)`)
	require.NoError(t, err)

	require.NoError(t, db.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (1)`); err != nil {
			return err
		}
		return db.WithinTransaction(ctx, func(ctx context.Context) error {
			_, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (2)`)
			return err
		})
	}))

	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM values_table`).Scan(&count))
	require.Equal(t, 2, count)

	err = db.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (3)`); err != nil {
			return err
		}
		inner := db.WithinTransaction(ctx, func(ctx context.Context) error {
			if _, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (4)`); err != nil {
				return err
			}
			return context.Canceled
		})
		require.ErrorIs(t, inner, context.Canceled)
		return inner
	})
	require.ErrorIs(t, err, context.Canceled)

	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM values_table`).Scan(&count))
	require.Equal(t, 2, count)
}

func TestAfterCommitRunsOnlyAfterOutermostCommit(t *testing.T) {
	// Arrange
	ctx := context.Background()
	db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	_, err = db.ExecContext(ctx, `CREATE TABLE values_table (value INTEGER)`)
	require.NoError(t, err)

	require.ErrorIs(t, AfterCommit(ctx, func(context.Context) error { return nil }), ErrNoTransaction)

	var ran []int
	require.NoError(t, db.WithinTransaction(ctx, func(ctx context.Context) error {
		require.NoError(t, AfterCommit(ctx, func(context.Context) error {
			ran = append(ran, 1)
			return nil
		}))
		return db.WithinTransaction(ctx, func(ctx context.Context) error {
			require.NoError(t, AfterCommit(ctx, func(context.Context) error {
				ran = append(ran, 2)
				return nil
			}))
			_, err := db.ExecContext(ctx, `INSERT INTO values_table VALUES (1)`)
			return err
		})
	}))
	require.Equal(t, []int{1, 2}, ran)

	ran = nil
	err = db.WithinTransaction(ctx, func(ctx context.Context) error {
		require.NoError(t, AfterCommit(ctx, func(context.Context) error {
			ran = append(ran, 1)
			return nil
		}))
		_, _ = db.ExecContext(ctx, `INSERT INTO values_table VALUES (2)`)
		return context.Canceled
	})
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, ran)
}

func TestAfterCommitHookFailureIsLoggedAndIgnored(t *testing.T) {
	// Arrange
	ctx := context.Background()
	db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()

	var secondRan bool
	require.NoError(t, db.WithinTransaction(ctx, func(ctx context.Context) error {
		require.NoError(t, AfterCommit(ctx, func(context.Context) error {
			return context.Canceled
		}))
		require.NoError(t, AfterCommit(ctx, func(context.Context) error {
			secondRan = true
			return nil
		}))
		return nil
	}))
	require.True(t, secondRan)
}

func TestAffectedRows(t *testing.T) {
	t.Run("should return the number of changed rows", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		_, err = db.ExecContext(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY)`)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO items(id) VALUES (1), (2)`)
		require.NoError(t, err)

		// Act
		result, err := db.ExecContext(ctx, `DELETE FROM items`)
		count, err := AffectedRows(result, err, "delete items")

		// Assert
		require.NoError(t, err)
		require.Equal(t, int64(2), count)
	})

	t.Run("should wrap the statement error", func(t *testing.T) {
		// Arrange
		cause := errors.New("disk I/O error")

		// Act
		count, err := AffectedRows(nil, cause, "update item")

		// Assert
		require.Zero(t, count)
		require.ErrorIs(t, err, cause)
		require.EqualError(t, err, "update item: disk I/O error")
	})
}

func TestCheckWrite(t *testing.T) {
	t.Run("should succeed when the statement changes a row", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		_, err = db.ExecContext(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY)`)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO items(id) VALUES (1)`)
		require.NoError(t, err)

		// Act
		result, err := db.ExecContext(ctx, `UPDATE items SET id = 2 WHERE id = 1`)

		// Assert
		require.NoError(t, CheckWrite(result, err, "update item", "Item not found"))
	})

	t.Run("should return not found when the statement changes no rows", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		db, err := NewPool(ctx, filepath.Join(t.TempDir(), "my-sound.db"))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		_, err = db.ExecContext(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY)`)
		require.NoError(t, err)

		// Act
		result, err := db.ExecContext(ctx, `DELETE FROM items WHERE id = 1`)
		failure := CheckWrite(result, err, "delete item", "Item not found")

		// Assert
		var appErr *apperr.AppError
		require.ErrorAs(t, failure, &appErr)
		require.Equal(t, apperr.ResourceNotFound.Code, appErr.Code)
		require.Equal(t, "Item not found", appErr.Message)
	})

	t.Run("should wrap the statement error", func(t *testing.T) {
		// Arrange
		cause := errors.New("disk I/O error")

		// Act
		err := CheckWrite(nil, cause, "update item", "Item not found")

		// Assert
		require.ErrorIs(t, err, cause)
		require.EqualError(t, err, "update item: disk I/O error")
	})
}
