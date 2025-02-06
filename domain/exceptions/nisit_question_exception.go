package exceptions

import "errors"

var (
	ErrNoQuestionFoundInThisNisit = errors.New("this nisit doesn't contain selected question")
	ErrInputInvalid               = errors.New("invalid input")
	ErrScoreInvalid               = errors.New("invalid score")
	ErrQuestionAlreadyAssign      = errors.New("this question are already in this nisit")
)
