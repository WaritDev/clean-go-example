package exceptions

import "errors"

var (
	ErrGoogleAuth     = errors.New("failed to authenticate")
	ErrDecodeUserInfo = errors.New("failed to decode user info")
)
