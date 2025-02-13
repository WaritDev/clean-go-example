package exceptions

import "errors"

var (
	ErrInvalidInterview   = errors.New("invalid interview request")
	ErrCompletedInterview = errors.New("this slot is already completed")
)
