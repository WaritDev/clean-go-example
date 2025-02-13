package exceptions

import "errors"

var (
	ErrApplicationInfoNotFound = errors.New("application not found")
	ErrInvalidFileFormat	   = errors.New("invalid file format")
)