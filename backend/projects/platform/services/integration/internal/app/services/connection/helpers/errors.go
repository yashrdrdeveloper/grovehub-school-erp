package helpers

import "errors"

import errorcode "grovehub/services/integration/internal/app/constants/error"

// Canonical connection service errors are shared by independent operations.
var (
	ErrInvalidConnection  = errorcode.ErrInvalidConnection
	ErrConnectionNotReady = errors.New(errorcode.ConnectionNotReadyMessage)
	ErrOAuthUnavailable   = errors.New(errorcode.OAuthUnavailableMessage)
	ErrOAuthInvalid       = errors.New(errorcode.OAuthInvalidMessage)
	ErrConnectionInactive = errors.New(errorcode.ConnectionInactiveMessage)
	ErrPushUnavailable    = errors.New(errorcode.PushUnavailableMessage)
)
