package domain

import "errors"

var ErrInvalidPolicy = errors.New("invalid file policy")
var ErrNotFound = errors.New("file not found")
var ErrUploadIneligible = errors.New("file is not eligible for upload renewal")
var ErrObjectExists = errors.New("object exists; confirm the file")

type Rejection struct{ Reason string }

func (r *Rejection) Error() string { return r.Reason }
