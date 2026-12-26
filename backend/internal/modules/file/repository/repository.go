// Package repository defines persistence operations owned by the File module.
package repository

import (
	"context"

	"github.com/larb26656/plot/backend/internal/modules/file/domain"
)

type Record struct {
	ID, Key, OriginalName, Allowed, Validator string
	Bucket                                    domain.Bucket
	Limit, Created, Deadline                  int64
}
type Verification struct {
	State                             domain.State
	Allowed, Validator, Reason, Media string
	Size, Deadline                    int64
}
type Candidate struct {
	ID       string
	State    domain.State
	Deadline int64
}
// Repository persists Files. Lookups that do not return a File expose
// domain.ErrNotFound instead of persistence-specific errors such as
// sql.ErrNoRows.
type Repository interface {
	Create(context.Context, Record) error
	UploadAccess(context.Context, string) (int64, domain.State, error)
	Verification(context.Context, string) (Verification, error)
	Reject(context.Context, string, string) (bool, error)
	Confirm(context.Context, string, string, int64, int64) (bool, error)
	State(context.Context, string) (domain.State, error)
	ReadPolicy(context.Context, string) (domain.Bucket, domain.State, error)
	ReadAccess(context.Context, string, domain.Bucket) (string, error)
	Renewal(context.Context, string) (domain.State, int64, error)
	Candidates(context.Context, int64) ([]Candidate, error)
	Eligible(context.Context, string, int64) (bool, error)
	Delete(context.Context, string, string) error
}
