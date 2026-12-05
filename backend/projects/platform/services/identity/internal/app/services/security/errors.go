package security

import "errors"

var (
	ErrInvalidSession      = errors.New("session is invalid")
	ErrInvalidAccess       = errors.New("invalid access credential")
	ErrDelegatedSession    = errors.New("delegated session unavailable")
	ErrInactiveAccount     = errors.New("account is not active")
	ErrVerifierUnavailable = errors.New("access verifier unavailable")
)
