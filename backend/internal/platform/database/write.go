package database

import (
	"database/sql"
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// AffectedRows wraps a write error and returns how many rows the statement changed.
func AffectedRows(result sql.Result, err error, operation string) (int64, error) {
	if err != nil {
		return 0, fmt.Errorf("%s: %w", operation, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("%s rows: %w", operation, err)
	}
	return count, nil
}

// CheckWrite reports a write failure. When the statement succeeds but changes
// no rows, it returns a not-found error with the given message.
func CheckWrite(result sql.Result, err error, operation, notFound string) error {
	count, err := AffectedRows(result, err, operation)
	if err != nil {
		return err
	}
	if count == 0 {
		return apperr.ResourceNotFound.New(notFound)
	}
	return nil
}
