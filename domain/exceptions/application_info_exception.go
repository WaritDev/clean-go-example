package exceptions

import "errors"

var (
	ErrApplicationInfoNotFound = errors.New("application not found")
)