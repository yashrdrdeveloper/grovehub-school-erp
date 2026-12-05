package credential

import "errors"

var (
	ErrInvalidPasswordLength = errors.New("invalid password length")
	ErrAlreadyConfigured     = errors.New("password already configured")
	ErrUnavailable           = errors.New("credential service unavailable")
	ErrInvalidPasswordHash   = errors.New("invalid password hash")
)
