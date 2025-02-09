package exceptions

import "errors"

var (
	ErrScheduleNotFound = errors.New("schedule not found or already complete")
)
