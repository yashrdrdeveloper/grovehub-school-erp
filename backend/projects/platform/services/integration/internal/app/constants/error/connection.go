package errorcode

import "errors"

const (
	InvalidConnectionMessage  = "invalid integration connection"
	ConnectionNotReadyMessage = "provider authorization is not implemented"
	OAuthUnavailableMessage   = "provider OAuth is not configured"
	OAuthInvalidMessage       = "invalid OAuth callback"
	ConnectionInactiveMessage = "connection not active"
	PushUnavailableMessage    = "Gmail Pub/Sub push is not configured"
	ConnectionNotFoundMessage = "integration connection not found"
	ForbiddenMessage          = "integration access denied"
)

var ErrInvalidConnection = errors.New(InvalidConnectionMessage)
var ErrOAuthInvalid = errors.New(OAuthInvalidMessage)
var ErrConnectionNotReady = errors.New(ConnectionNotReadyMessage)
var ErrOAuthUnavailable = errors.New(OAuthUnavailableMessage)
var ErrConnectionInactive = errors.New(ConnectionInactiveMessage)
var ErrPushUnavailable = errors.New(PushUnavailableMessage)
var ErrConnectionNotFound = errors.New(ConnectionNotFoundMessage)
var ErrForbidden = errors.New(ForbiddenMessage)
