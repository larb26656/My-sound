package domain

import "errors"

var (
	ErrInvalidPolicy    = errors.New("invalid file policy")
	ErrNotFound         = errors.New("file not found")
	ErrUploadIneligible = errors.New("file is not eligible for upload renewal")
	ErrObjectExists     = errors.New("object exists; confirm the file")
)

type Rejection struct{ Reason string }

func (r *Rejection) Error() string { return r.Reason }
