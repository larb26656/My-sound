// Package repository defines persistence operations owned by the File module.
package repository

import "context"

type Record struct {
	ID, Bucket, Key, OriginalName, Allowed, Validator string
	Limit, Created, Deadline                          int64
}
type Verification struct {
	State, Allowed, Validator, Reason, Media string
	Size, Deadline                           int64
}
type Candidate struct {
	ID, State string
	Deadline  int64
}
type Repository interface {
	Create(context.Context, Record, string, int64) error
	PutAccess(context.Context, string, string) (int64, int64, string, error)
	Verification(context.Context, string) (Verification, error)
	Reject(context.Context, string, string) (bool, error)
	Confirm(context.Context, string, string, int64, int64) (bool, error)
	State(context.Context, string) (string, error)
	ReadPolicy(context.Context, string) (string, string, error)
	AddGet(context.Context, string, string, int64) error
	ReadAccess(context.Context, string, string, bool) (string, int64, error)
	Renewal(context.Context, string) (string, int64, error)
	AddPut(context.Context, string, string, int64) error
	Candidates(context.Context, int64) ([]Candidate, error)
	Eligible(context.Context, string, int64) (bool, error)
	Delete(context.Context, string, string) error
}
