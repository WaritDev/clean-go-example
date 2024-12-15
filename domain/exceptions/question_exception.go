package exceptions

import "errors"

var (
	ErrFieldRequired   = errors.New("field required")
	ErrInvalidEnumType = errors.New("invalid type")
)
