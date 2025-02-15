package exceptions

import "errors"

var (
	ErrInterviewNotFound    = errors.New("interview not found")
	ErrNisitNotFound        = errors.New("nisit not found")
	ErrAlreadyReserved      = errors.New("this id are already reserve")
	ErrNotReserved          = errors.New("this id are not reserved")
	ErrParticipantsNotFound = errors.New("this id doesn't send form")
)
